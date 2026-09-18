package app

import (
	"bytes"
	"context"
	"encoding/json"
	"fmt"
	"io"
	"log"
	"net"
	"net/http"
	"net/http/httptest"
	"path/filepath"
	"slices"
	"strconv"
	"strings"
	"testing"
	"time"

	"caatv/internal/control"
	"caatv/internal/store"
	"caatv/ui"
)

func TestCastReceiverProgressAndDLNAPosition(t *testing.T) {
	t.Parallel()

	application := newCastTestApp(t)
	handler := application.Routes()

	start := doCastTestRequest(t, handler, http.MethodPost, "/api/cast/start", map[string]any{
		"url":   "https://example.com/video.mp4",
		"title": "Example Video",
	})
	if start.Code != http.StatusOK {
		t.Fatalf("start status=%d body=%s", start.Code, start.Body.String())
	}
	var status CastStatus
	decodeCastTestJSON(t, start.Body, &status)
	if !status.Active || status.Mode != "media" || status.ID == "" {
		t.Fatalf("unexpected start status: %+v", status)
	}

	update := doCastTestRequest(t, handler, http.MethodPost, "/api/cast/receiver", map[string]any{
		"id":              status.ID,
		"status":          "playing",
		"positionSeconds": 42,
		"durationSeconds": 120,
		"playbackRate":    1.5,
	})
	if update.Code != http.StatusOK {
		t.Fatalf("receiver update status=%d body=%s", update.Code, update.Body.String())
	}

	seek := doCastTestRequest(t, handler, http.MethodPost, "/api/cast/control", map[string]any{
		"action": "seek",
		"value":  75,
	})
	if seek.Code != http.StatusOK {
		t.Fatalf("seek status=%d body=%s", seek.Code, seek.Body.String())
	}
	decodeCastTestJSON(t, seek.Body, &status)
	if status.Command != "seek" || status.PositionSeconds != 75 || status.DurationSeconds != 120 || status.PlaybackRate != 1.5 {
		t.Fatalf("unexpected seek status: %+v", status)
	}

	position := doDLNATestRequest(t, handler, "GetPositionInfo", `<u:GetPositionInfo xmlns:u="urn:schemas-upnp-org:service:AVTransport:1"><InstanceID>0</InstanceID></u:GetPositionInfo>`)
	if position.Code != http.StatusOK {
		t.Fatalf("position status=%d body=%s", position.Code, position.Body.String())
	}
	body := position.Body.String()
	if !strings.Contains(body, "<TrackDuration>00:02:00</TrackDuration>") || !strings.Contains(body, "<RelTime>00:01:15</RelTime>") {
		t.Fatalf("position response missing real timing: %s", body)
	}

	dlnaSeek := doDLNATestRequest(t, handler, "Seek", `<u:Seek xmlns:u="urn:schemas-upnp-org:service:AVTransport:1"><InstanceID>0</InstanceID><Unit>REL_TIME</Unit><Target>00:00:12</Target></u:Seek>`)
	if dlnaSeek.Code != http.StatusOK {
		t.Fatalf("dlna seek status=%d body=%s", dlnaSeek.Code, dlnaSeek.Body.String())
	}
	current := application.currentCastStatus()
	if current.Command != "seek" || current.PositionSeconds != 12 {
		t.Fatalf("DLNA seek did not update cast status: %+v", current)
	}

	nptSeek := doDLNATestRequest(t, handler, "Seek", `<u:Seek xmlns:u="urn:schemas-upnp-org:service:AVTransport:1"><InstanceID>0</InstanceID><Unit>X_DLNA_SeekTime</Unit><Target>npt=00:00:18.500-</Target></u:Seek>`)
	if nptSeek.Code != http.StatusOK {
		t.Fatalf("dlna npt seek status=%d body=%s", nptSeek.Code, nptSeek.Body.String())
	}
	current = application.currentCastStatus()
	if current.Command != "seek" || current.PositionSeconds != 18.5 {
		t.Fatalf("DLNA npt seek did not update cast status: %+v", current)
	}
}

func TestCastAudioDeviceSwitchExplainsUnavailableBackends(t *testing.T) {
	t.Parallel()
	application := newCastTestApp(t)
	media, err := application.startCast(context.Background(), castStartRequest{
		URL: "https://example.com/video.mp4", Title: "Audio route", Mode: "media",
	}, "test")
	if err != nil {
		t.Fatal(err)
	}
	application.castMu.Lock()
	application.castSession.Backend = "html5"
	application.castMu.Unlock()
	status, err := application.switchCastAudioDevice(context.Background(), "", "测试")
	if err != nil || status.ID != media.ID || status.AudioDeviceID != "" || status.AudioDeviceName == "" {
		t.Fatalf("system-default route should remain available on HTML5: status=%+v err=%v", status, err)
	}
	if _, err := application.switchCastAudioDevice(context.Background(), "endpoint-2", "测试"); err == nil || !strings.Contains(err.Error(), "mpv") {
		t.Fatalf("specific HTML5 route without mpv should explain the requirement: %v", err)
	}

	application.castMu.Lock()
	application.castSession.Mode = "page"
	application.castMu.Unlock()
	if _, err := application.switchCastAudioDevice(context.Background(), "endpoint-2", "测试"); err == nil || !strings.Contains(err.Error(), "浏览器") {
		t.Fatalf("page cast should explain browser-owned audio: %v", err)
	}
}

func TestCastReceiverHeartbeatAndStaleStatus(t *testing.T) {
	t.Parallel()

	application := newCastTestApp(t)
	handler := application.Routes()

	start := doCastTestRequest(t, handler, http.MethodPost, "/api/cast/start", map[string]any{
		"url":   "https://example.com/movie.mp4",
		"title": "Heartbeat Movie",
		"mode":  "media",
	})
	if start.Code != http.StatusOK {
		t.Fatalf("start status=%d body=%s", start.Code, start.Body.String())
	}
	var status CastStatus
	decodeCastTestJSON(t, start.Body, &status)
	heartbeat := doCastTestRequest(t, handler, http.MethodPost, "/api/cast/receiver", map[string]any{
		"id":     status.ID,
		"status": "paused",
	})
	if heartbeat.Code != http.StatusOK {
		t.Fatalf("heartbeat status=%d body=%s", heartbeat.Code, heartbeat.Body.String())
	}
	current := application.currentCastStatus()
	if current.ReceiverUpdatedAt.IsZero() || current.Status != "paused" || current.Error != "" {
		t.Fatalf("receiver heartbeat not reflected: %+v", current)
	}

	application.castMu.Lock()
	application.castSession.ReceiverUpdatedAt = time.Now().Add(-castReceiverStaleAfter - time.Second)
	application.castMu.Unlock()
	stale := application.currentCastStatus()
	if stale.Status != "error" || !strings.Contains(stale.Error, "心跳超时") {
		t.Fatalf("stale receiver not reported: %+v", stale)
	}

	closing := doCastTestRequest(t, handler, http.MethodPost, "/api/cast/receiver", map[string]any{
		"id":     status.ID,
		"status": "stopped",
		"error":  "投屏接收页已关闭",
	})
	if closing.Code != http.StatusOK {
		t.Fatalf("closing status=%d body=%s", closing.Code, closing.Body.String())
	}
	closed := application.currentCastStatus()
	if closed.Active || closed.Status != "stopped" {
		t.Fatalf("receiver closing should stop media cast: %+v", closed)
	}
}

func TestCastReceiverPersistsResumePointAndSavedReplayUsesIt(t *testing.T) {
	t.Parallel()

	application := newCastTestApp(t)
	handler := application.Routes()
	start := doCastTestRequest(t, handler, http.MethodPost, "/api/cast/start", map[string]any{
		"url": "https://example.com/bilibili-episode.mp4", "title": "B站测试视频", "mode": "media",
	})
	if start.Code != http.StatusOK {
		t.Fatalf("start status=%d body=%s", start.Code, start.Body.String())
	}
	var status CastStatus
	decodeCastTestJSON(t, start.Body, &status)
	update := doCastTestRequest(t, handler, http.MethodPost, "/api/cast/receiver", map[string]any{
		"id": status.ID, "status": "paused", "positionSeconds": 125.8, "durationSeconds": 1800,
	})
	if update.Code != http.StatusOK {
		t.Fatalf("update status=%d body=%s", update.Code, update.Body.String())
	}
	history := application.store.CastHistory()
	if len(history) != 1 || history[0].ResumeSeconds != 125 || history[0].DurationSeconds != 1800 {
		t.Fatalf("resume point not persisted: %+v", history)
	}
	replay := castRequestFromHistory(history[0])
	prepared, err := prepareCastStart(replay, "最近投屏")
	if err != nil {
		t.Fatal(err)
	}
	if prepared.StartTime != 125 {
		t.Fatalf("saved replay start=%v", prepared.StartTime)
	}

	ended := doCastTestRequest(t, handler, http.MethodPost, "/api/cast/receiver", map[string]any{
		"id": status.ID, "status": "ended", "positionSeconds": 1800, "durationSeconds": 1800,
	})
	if ended.Code != http.StatusOK {
		t.Fatalf("ended status=%d body=%s", ended.Code, ended.Body.String())
	}
	if got := application.store.CastHistory()[0].ResumeSeconds; got != 0 {
		t.Fatalf("completed resume point=%v", got)
	}
}

func TestDLNACommonQueryActions(t *testing.T) {
	t.Parallel()

	application := newCastTestApp(t)
	handler := application.Routes()

	start := doCastTestRequest(t, handler, http.MethodPost, "/api/cast/start", map[string]any{
		"url":   "https://example.com/common.mp4",
		"title": "Common Video",
	})
	if start.Code != http.StatusOK {
		t.Fatalf("start status=%d body=%s", start.Code, start.Body.String())
	}
	var status CastStatus
	decodeCastTestJSON(t, start.Body, &status)
	update := doCastTestRequest(t, handler, http.MethodPost, "/api/cast/receiver", map[string]any{
		"id":              status.ID,
		"status":          "playing",
		"positionSeconds": 9,
		"durationSeconds": 65,
	})
	if update.Code != http.StatusOK {
		t.Fatalf("receiver update status=%d body=%s", update.Code, update.Body.String())
	}

	media := doDLNATestRequest(t, handler, "GetMediaInfo", `<u:GetMediaInfo xmlns:u="urn:schemas-upnp-org:service:AVTransport:1"><InstanceID>0</InstanceID></u:GetMediaInfo>`)
	if media.Code != http.StatusOK {
		t.Fatalf("media info status=%d body=%s", media.Code, media.Body.String())
	}
	mediaBody := media.Body.String()
	if !strings.Contains(mediaBody, "<MediaDuration>00:01:05</MediaDuration>") || !strings.Contains(mediaBody, "<CurrentURI>https://example.com/common.mp4</CurrentURI>") {
		t.Fatalf("media info missing current media: %s", mediaBody)
	}
	if !strings.Contains(mediaBody, "DIDL-Lite") || !strings.Contains(mediaBody, "Common Video") {
		t.Fatalf("media info missing DIDL metadata: %s", mediaBody)
	}
	if !strings.Contains(mediaBody, "http-get:*:video/mp4:*") {
		t.Fatalf("media info missing concrete protocolInfo: %s", mediaBody)
	}

	position := doDLNATestRequest(t, handler, "GetPositionInfo", `<u:GetPositionInfo xmlns:u="urn:schemas-upnp-org:service:AVTransport:1"><InstanceID>0</InstanceID></u:GetPositionInfo>`)
	if position.Code != http.StatusOK || !strings.Contains(position.Body.String(), "<TrackMetaData>") || !strings.Contains(position.Body.String(), "Common Video") {
		t.Fatalf("position info missing metadata status=%d body=%s", position.Code, position.Body.String())
	}

	settings := doDLNATestRequest(t, handler, "GetTransportSettings", `<u:GetTransportSettings xmlns:u="urn:schemas-upnp-org:service:AVTransport:1"><InstanceID>0</InstanceID></u:GetTransportSettings>`)
	if settings.Code != http.StatusOK || !strings.Contains(settings.Body.String(), "<PlayMode>NORMAL</PlayMode>") {
		t.Fatalf("transport settings status=%d body=%s", settings.Code, settings.Body.String())
	}

	capabilities := doDLNATestRequest(t, handler, "GetDeviceCapabilities", `<u:GetDeviceCapabilities xmlns:u="urn:schemas-upnp-org:service:AVTransport:1"><InstanceID>0</InstanceID></u:GetDeviceCapabilities>`)
	if capabilities.Code != http.StatusOK || !strings.Contains(capabilities.Body.String(), "<PlayMedia>NETWORK</PlayMedia>") {
		t.Fatalf("device capabilities status=%d body=%s", capabilities.Code, capabilities.Body.String())
	}
	playMode := doDLNATestRequest(t, handler, "SetPlayMode", `<u:SetPlayMode xmlns:u="urn:schemas-upnp-org:service:AVTransport:1"><InstanceID>0</InstanceID><NewPlayMode>NORMAL</NewPlayMode></u:SetPlayMode>`)
	if playMode.Code != http.StatusOK {
		t.Fatalf("set play mode status=%d body=%s", playMode.Code, playMode.Body.String())
	}

	actions := doDLNATestRequest(t, handler, "GetCurrentTransportActions", `<u:GetCurrentTransportActions xmlns:u="urn:schemas-upnp-org:service:AVTransport:1"><InstanceID>0</InstanceID></u:GetCurrentTransportActions>`)
	if actions.Code != http.StatusOK || !strings.Contains(actions.Body.String(), "<Actions>Stop,Pause,Play,Previous,Seek</Actions>") {
		t.Fatalf("transport actions status=%d body=%s", actions.Code, actions.Body.String())
	}

	presets := doDLNARenderingTestRequest(t, handler, "ListPresets", `<u:ListPresets xmlns:u="urn:schemas-upnp-org:service:RenderingControl:1"><InstanceID>0</InstanceID></u:ListPresets>`)
	if presets.Code != http.StatusOK || !strings.Contains(presets.Body.String(), "<CurrentPresetNameList>FactoryDefaults</CurrentPresetNameList>") {
		t.Fatalf("rendering presets status=%d body=%s", presets.Code, presets.Body.String())
	}
	selectPreset := doDLNARenderingTestRequest(t, handler, "SelectPreset", `<u:SelectPreset xmlns:u="urn:schemas-upnp-org:service:RenderingControl:1"><InstanceID>0</InstanceID><PresetName>FactoryDefaults</PresetName></u:SelectPreset>`)
	if selectPreset.Code != http.StatusOK {
		t.Fatalf("select preset status=%d body=%s", selectPreset.Code, selectPreset.Body.String())
	}
}

func TestDLNAMediaMetadataProtocolInfoByMediaType(t *testing.T) {
	t.Parallel()

	for _, tc := range []struct {
		name      string
		title     string
		url       string
		wantInfo  string
		wantClass string
	}{
		{
			name:      "mp4 URL",
			title:     "Movie",
			url:       "https://example.com/movie.mp4",
			wantInfo:  `protocolInfo="http-get:*:video/mp4:*"`,
			wantClass: "object.item.videoItem",
		},
		{
			name:      "HLS URL",
			title:     "Live",
			url:       "https://example.com/master.m3u8",
			wantInfo:  `protocolInfo="http-get:*:application/vnd.apple.mpegurl:*"`,
			wantClass: "object.item.videoItem",
		},
		{
			name:      "DASH URL",
			title:     "Dash",
			url:       "https://example.com/manifest.mpd",
			wantInfo:  `protocolInfo="http-get:*:application/dash+xml:*"`,
			wantClass: "object.item.videoItem",
		},
		{
			name:      "audio title fallback",
			title:     "upload.m4a",
			url:       "http://127.0.0.1:4545/api/files/media?id=file-1",
			wantInfo:  `protocolInfo="http-get:*:audio/mp4:*"`,
			wantClass: "object.item.audioItem.musicTrack",
		},
	} {
		t.Run(tc.name, func(t *testing.T) {
			t.Parallel()
			metadata := dlnaMediaMetadata(tc.title, tc.url)
			if !strings.Contains(metadata, tc.wantInfo) || !strings.Contains(metadata, tc.wantClass) {
				t.Fatalf("metadata missing protocol info or class:\n%s", metadata)
			}
		})
	}
}

func TestDLNAConnectionManagerProtocolInfo(t *testing.T) {
	t.Parallel()

	application := newCastTestApp(t)
	handler := application.Routes()

	description := doCastTestRequest(t, handler, http.MethodGet, "/dlna/description.xml", nil)
	if description.Code != http.StatusOK || !strings.Contains(description.Body.String(), "ConnectionManager") || !strings.Contains(description.Body.String(), "/dlna/control/connectionmanager") {
		t.Fatalf("description missing connection manager status=%d body=%s", description.Code, description.Body.String())
	}
	for _, required := range []string{
		`xmlns:dlna="urn:schemas-dlna-org:device-1-0"`,
		"<deviceType>urn:schemas-upnp-org:device:MediaRenderer:1</deviceType>",
		"<modelDescription>CAATV DLNA Digital Media Renderer</modelDescription>",
		"<dlna:X_DLNADOC>DMR-1.50</dlna:X_DLNADOC>",
		"<presentationURL>/cast</presentationURL>",
		"<serviceType>urn:schemas-upnp-org:service:AVTransport:1</serviceType>",
		"<serviceType>urn:schemas-upnp-org:service:RenderingControl:1</serviceType>",
		"<serviceType>urn:schemas-upnp-org:service:ConnectionManager:1</serviceType>",
		"<serviceType>urn:app-bilibili-com:service:NirvanaControl:3</serviceType>",
		"<SCPDURL>/dlna/NirvanaControl.xml</SCPDURL>",
		"<X_brandName>CAATV</X_brandName>",
		"<capability>254</capability>",
		"<mimetype>image/png</mimetype>",
		"<url>/dlna/icon.png</url>",
		"<width>120</width>",
		"<url>/dlna/icon-120.png</url>",
	} {
		if !strings.Contains(description.Body.String(), required) {
			t.Fatalf("description missing DLNA metadata %q in %s", required, description.Body.String())
		}
	}
	icon := doCastTestRequest(t, handler, http.MethodGet, "/dlna/icon.png", nil)
	if icon.Code != http.StatusOK || icon.Header().Get("Content-Type") != "image/png" || icon.Body.Len() == 0 {
		t.Fatalf("icon status=%d type=%q bytes=%d", icon.Code, icon.Header().Get("Content-Type"), icon.Body.Len())
	}
	largeIcon := doCastTestRequest(t, handler, http.MethodGet, "/dlna/icon-120.png", nil)
	if largeIcon.Code != http.StatusOK || largeIcon.Header().Get("Content-Type") != "image/png" || largeIcon.Body.Len() <= icon.Body.Len() {
		t.Fatalf("large icon status=%d type=%q bytes=%d small=%d", largeIcon.Code, largeIcon.Header().Get("Content-Type"), largeIcon.Body.Len(), icon.Body.Len())
	}
	scpd := doCastTestRequest(t, handler, http.MethodGet, "/dlna/connectionmanager.xml", nil)
	if scpd.Code != http.StatusOK || !strings.Contains(scpd.Body.String(), "GetProtocolInfo") {
		t.Fatalf("connection manager scpd status=%d body=%s", scpd.Code, scpd.Body.String())
	}
	if !supportsSSDPType("urn:schemas-upnp-org:service:ConnectionManager:1") {
		t.Fatalf("SSDP should support ConnectionManager search target")
	}
	if !supportsSSDPType("urn:schemas-upnp-org:service:ConnectionManager:2") || supportsSSDPType("urn:schemas-upnp-org:service:ConnectionManager:3") {
		t.Fatalf("SSDP compatibility response should support ConnectionManager v2 but not overclaim v3")
	}
	if !supportsSSDPType(msMediaReceiverRegistrarType) {
		t.Fatalf("SSDP should support Microsoft MediaReceiverRegistrar search target")
	}

	protocol := doDLNAConnectionTestRequest(t, handler, "GetProtocolInfo", `<u:GetProtocolInfo xmlns:u="urn:schemas-upnp-org:service:ConnectionManager:1"></u:GetProtocolInfo>`)
	if protocol.Code != http.StatusOK || !strings.Contains(protocol.Body.String(), "video/mp4") || !strings.Contains(protocol.Body.String(), "application/vnd.apple.mpegurl") || !strings.Contains(protocol.Body.String(), "DLNA.ORG_PN=AVC_MP4_MP_HD_720p_AAC") || !strings.Contains(protocol.Body.String(), "DLNA.ORG_PN=MP3") {
		t.Fatalf("protocol info status=%d body=%s", protocol.Code, protocol.Body.String())
	}
	protocolV2 := doDLNAConnectionTestRequestWithSOAPAction(t, handler, "GetProtocolInfo", "urn:schemas-upnp-org:service:ConnectionManager:2", `<u:GetProtocolInfo xmlns:u="urn:schemas-upnp-org:service:ConnectionManager:2"></u:GetProtocolInfo>`)
	if protocolV2.Code != http.StatusOK || !strings.Contains(protocolV2.Body.String(), `xmlns:u="urn:schemas-upnp-org:service:ConnectionManager:2"`) || !strings.Contains(protocolV2.Body.String(), "video/mp4") {
		t.Fatalf("v2 protocol info should preserve requested namespace status=%d body=%s", protocolV2.Code, protocolV2.Body.String())
	}
	ids := doDLNAConnectionTestRequest(t, handler, "GetCurrentConnectionIDs", `<u:GetCurrentConnectionIDs xmlns:u="urn:schemas-upnp-org:service:ConnectionManager:1"></u:GetCurrentConnectionIDs>`)
	if ids.Code != http.StatusOK || !strings.Contains(ids.Body.String(), "<ConnectionIDs>0</ConnectionIDs>") {
		t.Fatalf("connection ids status=%d body=%s", ids.Code, ids.Body.String())
	}
	info := doDLNAConnectionTestRequest(t, handler, "GetCurrentConnectionInfo", `<u:GetCurrentConnectionInfo xmlns:u="urn:schemas-upnp-org:service:ConnectionManager:1"><ConnectionID>0</ConnectionID></u:GetCurrentConnectionInfo>`)
	if info.Code != http.StatusOK || !strings.Contains(info.Body.String(), "<Direction>Input</Direction>") || !strings.Contains(info.Body.String(), "<Status>OK</Status>") {
		t.Fatalf("connection info status=%d body=%s", info.Code, info.Body.String())
	}
	prepare := doDLNAConnectionTestRequest(t, handler, "PrepareForConnection", `<u:PrepareForConnection xmlns:u="urn:schemas-upnp-org:service:ConnectionManager:1"><RemoteProtocolInfo>http-get:*:video/mp4:*</RemoteProtocolInfo><PeerConnectionManager></PeerConnectionManager><PeerConnectionID>-1</PeerConnectionID><Direction>Input</Direction></u:PrepareForConnection>`)
	if prepare.Code != http.StatusOK || !strings.Contains(prepare.Body.String(), "<ConnectionID>0</ConnectionID>") {
		t.Fatalf("prepare connection status=%d body=%s", prepare.Code, prepare.Body.String())
	}
	registrarSCPD := doCastTestRequest(t, handler, http.MethodGet, "/dlna/x-ms-mediareceiverregistrar.xml", nil)
	if registrarSCPD.Code != http.StatusOK || !strings.Contains(registrarSCPD.Body.String(), "IsAuthorized") || !strings.Contains(registrarSCPD.Body.String(), "IsValidated") {
		t.Fatalf("registrar scpd status=%d body=%s", registrarSCPD.Code, registrarSCPD.Body.String())
	}
	authorized := doDLNARegistrarTestRequest(t, handler, "IsAuthorized", `<u:IsAuthorized xmlns:u="urn:microsoft.com:service:X_MS_MediaReceiverRegistrar:1"><DeviceID>test</DeviceID></u:IsAuthorized>`)
	if authorized.Code != http.StatusOK || !strings.Contains(authorized.Body.String(), `<u:IsAuthorizedResponse xmlns:u="urn:microsoft.com:service:X_MS_MediaReceiverRegistrar:1"><Result>1</Result></u:IsAuthorizedResponse>`) {
		t.Fatalf("registrar IsAuthorized status=%d body=%s", authorized.Code, authorized.Body.String())
	}
	transportV2 := doDLNATestRequestWithSOAPAction(t, handler, "GetTransportInfo", "urn:schemas-upnp-org:service:AVTransport:2", `<u:GetTransportInfo xmlns:u="urn:schemas-upnp-org:service:AVTransport:2"><InstanceID>0</InstanceID></u:GetTransportInfo>`)
	if transportV2.Code != http.StatusOK || !strings.Contains(transportV2.Body.String(), `xmlns:u="urn:schemas-upnp-org:service:AVTransport:2"`) || !strings.Contains(transportV2.Body.String(), "<CurrentTransportStatus>OK</CurrentTransportStatus>") {
		t.Fatalf("v2 AVTransport response should preserve requested namespace status=%d body=%s", transportV2.Code, transportV2.Body.String())
	}
}

func TestDLNADescriptionsUseRequestBaseURL(t *testing.T) {
	t.Parallel()

	application := newCastTestApp(t)
	application.primaryURL = "http://192.168.1.3:4545"
	application.urls = []string{
		"http://192.168.1.3:4545",
		"http://100.127.238.59:4545",
		"http://127.0.0.1:4545",
	}
	handler := application.Routes()

	req := httptest.NewRequest(http.MethodGet, "http://100.127.238.59:4545/dlna/description.xml", nil)
	req.RemoteAddr = "100.67.152.74:12345"
	rec := httptest.NewRecorder()
	handler.ServeHTTP(rec, req)
	if rec.Code != http.StatusOK {
		t.Fatalf("description status=%d body=%s", rec.Code, rec.Body.String())
	}
	body := rec.Body.String()
	for _, required := range []string{
		"<URLBase>http://100.127.238.59:4545/</URLBase>",
		"<presentationURL>/cast</presentationURL>",
		"<SCPDURL>/dlna/connectionmanager.xml</SCPDURL>",
		"<controlURL>/dlna/control/connectionmanager</controlURL>",
	} {
		if !strings.Contains(body, required) {
			t.Fatalf("description missing request base URL %q in %s", required, body)
		}
	}
	if strings.Contains(body, "<URLBase>http://192.168.1.3:4545/</URLBase>") {
		t.Fatalf("description should not use primary LAN URL for 100.x request: %s", body)
	}

	dialReq := httptest.NewRequest(http.MethodGet, "http://100.127.238.59:4545/dial/description.xml", nil)
	dialReq.RemoteAddr = "100.67.152.74:12345"
	dialRec := httptest.NewRecorder()
	handler.ServeHTTP(dialRec, dialReq)
	if dialRec.Code != http.StatusOK || !strings.Contains(dialRec.Body.String(), "<URLBase>http://100.127.238.59:4545/</URLBase>") {
		t.Fatalf("DIAL description should use request base URL status=%d body=%s", dialRec.Code, dialRec.Body.String())
	}
}

func TestDLNASCPDActionArgumentLists(t *testing.T) {
	t.Parallel()

	application := newCastTestApp(t)
	handler := application.Routes()

	av := doCastTestRequest(t, handler, http.MethodGet, "/dlna/avtransport.xml", nil)
	if av.Code != http.StatusOK {
		t.Fatalf("avtransport scpd status=%d body=%s", av.Code, av.Body.String())
	}
	avBody := av.Body.String()
	for _, required := range []string{
		"<name>SetAVTransportURI</name><argumentList>",
		"<name>CurrentURI</name><direction>in</direction><relatedStateVariable>CurrentURI</relatedStateVariable>",
		"<name>CurrentURIMetaData</name><direction>in</direction><relatedStateVariable>CurrentURIMetaData</relatedStateVariable>",
		"<name>RelTime</name><direction>out</direction><relatedStateVariable>RelativeTimePosition</relatedStateVariable>",
		"<name>Actions</name><direction>out</direction><relatedStateVariable>CurrentTransportActions</relatedStateVariable>",
		"<name>A_ARG_TYPE_InstanceID</name><dataType>ui4</dataType>",
	} {
		if !strings.Contains(avBody, required) {
			t.Fatalf("AVTransport SCPD missing %q in %s", required, avBody)
		}
	}

	rc := doCastTestRequest(t, handler, http.MethodGet, "/dlna/renderingcontrol.xml", nil)
	if rc.Code != http.StatusOK {
		t.Fatalf("renderingcontrol scpd status=%d body=%s", rc.Code, rc.Body.String())
	}
	rcBody := rc.Body.String()
	for _, required := range []string{
		"<name>SetVolume</name><argumentList>",
		"<name>DesiredVolume</name><direction>in</direction><relatedStateVariable>Volume</relatedStateVariable>",
		"<name>Channel</name><direction>in</direction><relatedStateVariable>A_ARG_TYPE_Channel</relatedStateVariable>",
		"<name>PresetName</name><direction>in</direction><relatedStateVariable>A_ARG_TYPE_PresetName</relatedStateVariable>",
	} {
		if !strings.Contains(rcBody, required) {
			t.Fatalf("RenderingControl SCPD missing %q in %s", required, rcBody)
		}
	}

	cm := doCastTestRequest(t, handler, http.MethodGet, "/dlna/connectionmanager.xml", nil)
	if cm.Code != http.StatusOK {
		t.Fatalf("connectionmanager scpd status=%d body=%s", cm.Code, cm.Body.String())
	}
	cmBody := cm.Body.String()
	for _, required := range []string{
		"<name>GetProtocolInfo</name><argumentList>",
		"<name>Sink</name><direction>out</direction><relatedStateVariable>SinkProtocolInfo</relatedStateVariable>",
		"<name>RemoteProtocolInfo</name><direction>in</direction><relatedStateVariable>A_ARG_TYPE_ProtocolInfo</relatedStateVariable>",
		"<name>ConnectionID</name><direction>out</direction><relatedStateVariable>A_ARG_TYPE_ConnectionID</relatedStateVariable>",
		"<name>Status</name><direction>out</direction><relatedStateVariable>A_ARG_TYPE_ConnectionStatus</relatedStateVariable>",
	} {
		if !strings.Contains(cmBody, required) {
			t.Fatalf("ConnectionManager SCPD missing %q in %s", required, cmBody)
		}
	}
}

func TestSSDPAliveMessagesAdvertiseRendererServices(t *testing.T) {
	t.Parallel()

	messages := ssdpAliveMessages("test-uuid", "test-dial-uuid", "http://127.0.0.1:4545")
	joined := strings.Join(messages, "\n")
	for _, target := range []string{
		"upnp:rootdevice",
		"uuid:test-uuid",
		"urn:schemas-upnp-org:device:MediaRenderer:1",
		"urn:schemas-upnp-org:device:MediaRenderer:2",
		"urn:schemas-upnp-org:service:AVTransport:1",
		"urn:schemas-upnp-org:service:AVTransport:2",
		"urn:schemas-upnp-org:service:RenderingControl:1",
		"urn:schemas-upnp-org:service:RenderingControl:2",
		"urn:schemas-upnp-org:service:ConnectionManager:1",
		"urn:schemas-upnp-org:service:ConnectionManager:2",
		dialServiceType,
	} {
		if !strings.Contains(joined, "NT: "+target) {
			t.Fatalf("missing SSDP alive target %q in %s", target, joined)
		}
	}
	if !strings.Contains(joined, "NTS: ssdp:alive") || !strings.Contains(joined, "LOCATION: http://127.0.0.1:4545/dlna/description.xml") {
		t.Fatalf("alive messages missing required headers: %s", joined)
	}
	if !strings.Contains(joined, "BOOTID.UPNP.ORG: 1") || !strings.Contains(joined, "CONFIGID.UPNP.ORG: 1") {
		t.Fatalf("alive messages missing UPnP 1.1 compatibility headers: %s", joined)
	}
	if !strings.Contains(joined, "Application-URL: http://127.0.0.1:4545/dial/apps/") {
		t.Fatalf("DIAL alive message missing Application-URL: %s", joined)
	}
	if !strings.Contains(joined, "USN: uuid:test-dial-uuid::"+dialServiceType) {
		t.Fatalf("DIAL alive message should use independent DIAL UUID: %s", joined)
	}

	response := ssdpSearchResponse("test-uuid", "http://127.0.0.1:4545", "urn:schemas-upnp-org:service:ConnectionManager:1")
	if !strings.Contains(response, "ST: urn:schemas-upnp-org:service:ConnectionManager:1") || !strings.Contains(response, "USN: uuid:test-uuid::urn:schemas-upnp-org:service:ConnectionManager:1") {
		t.Fatalf("connection manager search response missing target headers: %s", response)
	}
	if !strings.Contains(response, "DATE: ") || !strings.Contains(response, "CACHE-CONTROL: max-age="+strconv.Itoa(ssdpMaxAgeSeconds)) || !strings.Contains(response, "BOOTID.UPNP.ORG: 1") || !strings.Contains(response, "CONFIGID.UPNP.ORG: 1") {
		t.Fatalf("search response missing standard compatibility headers: %s", response)
	}
	if !strings.Contains(response, "SERVER: ") || !strings.Contains(response, "UPnP/1.0") || !strings.Contains(response, "X_DLNADOC: "+dlnaDeviceClass) {
		t.Fatalf("search response missing DLNA compatibility headers: %s", response)
	}
}

func TestStableDiscoveryUUIDsAreRFC4122Version5(t *testing.T) {
	t.Parallel()

	dlna := stableDLNAUUID("CAATV-DLNA-Sidecar", "http://192.168.1.3:4545")
	dial := stableDIALUUID("CAATV-DLNA-Sidecar", "http://192.168.1.3:4545")
	if dlna == dial {
		t.Fatalf("DLNA and DIAL UUIDs should be distinct: %s", dlna)
	}
	if stableDLNAUUID("CAATV-DLNA-Sidecar", "http://192.168.1.3:4545") != dlna {
		t.Fatalf("DLNA UUID should be stable")
	}
	for label, uuid := range map[string]string{
		"dlna": dlna,
		"dial": dial,
	} {
		parts := strings.Split(uuid, "-")
		if len(parts) != 5 || len(parts[0]) != 8 || len(parts[1]) != 4 || len(parts[2]) != 4 || len(parts[3]) != 4 || len(parts[4]) != 12 {
			t.Fatalf("%s UUID has invalid shape: %s", label, uuid)
		}
		if parts[2][0] != '5' {
			t.Fatalf("%s UUID should use RFC4122 version 5 bits: %s", label, uuid)
		}
		if !strings.Contains("89ab", strings.ToLower(parts[3][:1])) {
			t.Fatalf("%s UUID should use RFC4122 variant bits: %s", label, uuid)
		}
		if uuid != strings.ToLower(uuid) {
			t.Fatalf("%s UUID should be lowercase for stable wire output: %s", label, uuid)
		}
	}
}

func TestSSDPMultiConnWritesEverySocket(t *testing.T) {
	t.Parallel()

	first := &fakeSSDPConn{}
	second := &fakeSSDPConn{}
	multi := &ssdpMultiConn{conns: []ssdpPacketConn{first, second}}
	payload := []byte("NOTIFY * HTTP/1.1\r\n\r\n")
	n, err := multi.WriteToUDP(payload, &net.UDPAddr{IP: net.ParseIP("239.255.255.250"), Port: 1900})
	if err != nil {
		t.Fatalf("multi write failed: %v", err)
	}
	if n != len(payload) || first.writes != 1 || second.writes != 1 {
		t.Fatalf("unexpected multi write result n=%d first=%d second=%d", n, first.writes, second.writes)
	}
	if err := multi.Close(); err != nil {
		t.Fatalf("multi close failed: %v", err)
	}
	if first.closed != 1 || second.closed != 1 {
		t.Fatalf("expected both sockets to close once, first=%d second=%d", first.closed, second.closed)
	}
}

func TestSSDPResponseURLMatchesRemoteLAN(t *testing.T) {
	t.Parallel()

	urls := []string{
		"http://192.168.1.3:4545",
		"http://10.7.3.4:4545",
		"http://100.127.238.59:4545",
		"http://127.0.0.1:4545",
	}
	got := ssdpURLForRemoteAddr(urls[0], urls, &net.UDPAddr{IP: net.ParseIP("10.7.3.20"), Port: 1900})
	if want := "http://10.7.3.4:4545"; got != want {
		t.Fatalf("remote 10.x URL=%q, want %q", got, want)
	}
	got = ssdpURLForRemoteAddr(urls[0], urls, &net.UDPAddr{IP: net.ParseIP("192.168.1.80"), Port: 1900})
	if want := "http://192.168.1.3:4545"; got != want {
		t.Fatalf("remote 192.168 URL=%q, want %q", got, want)
	}
	got = ssdpURLForRemoteAddr(urls[0], urls, &net.UDPAddr{IP: net.ParseIP("172.20.4.9"), Port: 1900})
	if got != urls[0] {
		t.Fatalf("unmatched remote should fall back to primary URL, got %q", got)
	}
	if !sameSSDPLocalNetwork(net.ParseIP("100.127.238.59"), net.ParseIP("100.67.152.74")) {
		t.Fatalf("100.64/10 fallback should match Tailscale/CGNAT peers")
	}
}

func TestSSDPNetworkCIDRMatchHandlesNon24LAN(t *testing.T) {
	t.Parallel()

	_, network, err := net.ParseCIDR("192.168.0.0/23")
	if err != nil {
		t.Fatalf("parse CIDR: %v", err)
	}
	if !sameSSDPNetworkByCIDR(net.ParseIP("192.168.1.3"), net.ParseIP("192.168.0.80"), []net.IPNet{*network}) {
		t.Fatalf("expected /23 network to match 192.168.1.3 and 192.168.0.80")
	}
	if sameSSDPLocalNetwork(net.ParseIP("192.168.1.3"), net.ParseIP("192.168.0.80")) {
		t.Fatalf("heuristic /24 fallback should not claim this cross-/24 pair")
	}
}

func TestSSDPSearchPreservesCommonVersionTargets(t *testing.T) {
	t.Parallel()

	rendererV1 := ssdpSearchResponses("test-uuid", "test-dial-uuid", "http://127.0.0.1:4545", "urn:schemas-upnp-org:device:MediaRenderer:1")
	if len(rendererV1) != 1 || !strings.Contains(rendererV1[0], "ST: urn:schemas-upnp-org:device:MediaRenderer:1") || !strings.Contains(rendererV1[0], "USN: uuid:test-uuid::urn:schemas-upnp-org:device:MediaRenderer:1") {
		t.Fatalf("expected MediaRenderer v1 search to receive matching v1 compatibility response: %v", rendererV1)
	}
	renderer := ssdpSearchResponses("test-uuid", "test-dial-uuid", "http://127.0.0.1:4545", "urn:schemas-upnp-org:device:MediaRenderer:2")
	if len(renderer) != 1 || !strings.Contains(renderer[0], "ST: urn:schemas-upnp-org:device:MediaRenderer:2") || !strings.Contains(renderer[0], "USN: uuid:test-uuid::urn:schemas-upnp-org:device:MediaRenderer:2") {
		t.Fatalf("expected MediaRenderer v2 search to receive matching v2 response: %v", renderer)
	}
	transport := ssdpSearchResponses("test-uuid", "test-dial-uuid", "http://127.0.0.1:4545", "urn:schemas-upnp-org:service:AVTransport:2")
	if len(transport) != 1 || !strings.Contains(transport[0], "ST: urn:schemas-upnp-org:service:AVTransport:2") || !strings.Contains(transport[0], "USN: uuid:test-uuid::urn:schemas-upnp-org:service:AVTransport:2") {
		t.Fatalf("expected AVTransport v2 search to receive matching v2 response: %v", transport)
	}
	transportV3 := ssdpSearchResponses("test-uuid", "test-dial-uuid", "http://127.0.0.1:4545", "urn:schemas-upnp-org:service:AVTransport:3")
	if len(transportV3) != 0 {
		t.Fatalf("renderer should not overclaim unsupported AVTransport v3: %v", transportV3)
	}
	registrar := ssdpSearchResponses("test-uuid", "test-dial-uuid", "http://127.0.0.1:4545", msMediaReceiverRegistrarType)
	if len(registrar) != 1 || !strings.Contains(registrar[0], "ST: "+msMediaReceiverRegistrarType) {
		t.Fatalf("expected Microsoft registrar search response: %v", registrar)
	}
	contentDirectory := ssdpSearchResponses("test-uuid", "test-dial-uuid", "http://127.0.0.1:4545", "urn:schemas-upnp-org:service:ContentDirectory:1")
	if len(contentDirectory) != 0 {
		t.Fatalf("renderer should not claim ContentDirectory support: %v", contentDirectory)
	}
}

func TestSSDPStartedStatusIncludesInterfaces(t *testing.T) {
	t.Parallel()

	status := ssdpStartedStatus([]string{"WLAN 192.168.1.3", "Ethernet 10.0.0.8"})
	if !strings.Contains(status, "WLAN 192.168.1.3") || !strings.Contains(status, "Ethernet 10.0.0.8") {
		t.Fatalf("status should include listener labels: %q", status)
	}
}

func TestConfigureSSDPConnAcceptsUDPSocket(t *testing.T) {
	t.Parallel()

	conn, err := net.ListenUDP("udp4", &net.UDPAddr{IP: net.IPv4zero, Port: 0})
	if err != nil {
		t.Fatalf("listen UDP: %v", err)
	}
	defer conn.Close()
	if err := configureSSDPConn(conn, nil); err != nil {
		t.Fatalf("configure fallback SSDP socket: %v", err)
	}
}

func TestSSDPSearchAllReturnsSpecificTargets(t *testing.T) {
	t.Parallel()

	responses := ssdpSearchResponses("test-uuid", "test-dial-uuid", "http://127.0.0.1:4545", "ssdp:all")
	if len(responses) != len(ssdpAdvertiseTargets("test-uuid", "test-dial-uuid")) {
		t.Fatalf("expected one response per advertised target, got %d responses: %v", len(responses), responses)
	}
	joined := strings.Join(responses, "\n")
	if strings.Contains(joined, "ST: ssdp:all") {
		t.Fatalf("ssdp:all should expand to concrete search target responses: %s", joined)
	}
	for _, target := range ssdpAdvertiseTargets("test-uuid", "test-dial-uuid") {
		if !strings.Contains(joined, "ST: "+target.ST) || !strings.Contains(joined, "USN: "+ssdpUSN(target.UUID, target.ST)) {
			t.Fatalf("missing concrete SSDP search response for %q in %s", target.ST, joined)
		}
	}
	if !strings.Contains(joined, "LOCATION: http://127.0.0.1:4545/dlna/description.xml") {
		t.Fatalf("DLNA search responses missing description location: %s", joined)
	}
	if !strings.Contains(joined, "LOCATION: http://127.0.0.1:4545/dial/description.xml") || !strings.Contains(joined, "Application-URL: http://127.0.0.1:4545/dial/apps/") {
		t.Fatalf("DIAL search response missing location or Application-URL: %s", joined)
	}
	if !strings.Contains(joined, "USN: uuid:test-dial-uuid::"+dialServiceType) {
		t.Fatalf("DIAL search response should use independent DIAL UUID: %s", joined)
	}
	dialByUUID := ssdpSearchResponses("test-uuid", "test-dial-uuid", "http://127.0.0.1:4545", "uuid:test-dial-uuid")
	if len(dialByUUID) != 1 || !strings.Contains(dialByUUID[0], "LOCATION: http://127.0.0.1:4545/dial/description.xml") || !strings.Contains(dialByUUID[0], "USN: uuid:test-dial-uuid") {
		t.Fatalf("DIAL UUID search should return DIAL description response: %v", dialByUUID)
	}
}

func TestSSDPByebyeMessagesAdvertiseRendererServices(t *testing.T) {
	t.Parallel()

	messages := ssdpByebyeMessages("test-uuid", "test-dial-uuid")
	if len(messages) != len(ssdpAdvertiseTargets("test-uuid", "test-dial-uuid")) {
		t.Fatalf("expected one byebye per advertised target, got %d messages: %v", len(messages), messages)
	}
	joined := strings.Join(messages, "\n")
	for _, target := range ssdpAdvertiseTargets("test-uuid", "test-dial-uuid") {
		if !strings.Contains(joined, "NT: "+target.ST) || !strings.Contains(joined, "USN: "+ssdpUSN(target.UUID, target.ST)) {
			t.Fatalf("missing SSDP byebye target %q in %s", target.ST, joined)
		}
	}
	if !strings.Contains(joined, "NTS: ssdp:byebye") {
		t.Fatalf("byebye messages missing NTS header: %s", joined)
	}
	if !strings.Contains(joined, "BOOTID.UPNP.ORG: 1") || !strings.Contains(joined, "CONFIGID.UPNP.ORG: 1") {
		t.Fatalf("byebye messages missing UPnP 1.1 compatibility headers: %s", joined)
	}
	if strings.Contains(joined, "LOCATION:") || strings.Contains(joined, "CACHE-CONTROL:") {
		t.Fatalf("byebye messages should not advertise live cache or location headers: %s", joined)
	}
}

func TestSSDPSearchIgnoresDifferentUUID(t *testing.T) {
	t.Parallel()

	responses := ssdpSearchResponses("test-uuid", "test-dial-uuid", "http://127.0.0.1:4545", "uuid:other-device")
	if len(responses) != 0 {
		t.Fatalf("expected no response for a different UUID search target, got %v", responses)
	}
}

func TestDLNAQueueNextAndPreviousActions(t *testing.T) {
	t.Parallel()

	application := newCastTestApp(t)
	handler := application.Routes()

	start := doCastTestRequest(t, handler, http.MethodPost, "/api/cast/start", map[string]any{
		"url":   "https://example.com/current.mp4",
		"title": "Current Video",
	})
	if start.Code != http.StatusOK {
		t.Fatalf("start status=%d body=%s", start.Code, start.Body.String())
	}
	var status CastStatus
	decodeCastTestJSON(t, start.Body, &status)
	update := doCastTestRequest(t, handler, http.MethodPost, "/api/cast/receiver", map[string]any{
		"id":              status.ID,
		"status":          "playing",
		"positionSeconds": 40,
		"durationSeconds": 120,
	})
	if update.Code != http.StatusOK {
		t.Fatalf("receiver update status=%d body=%s", update.Code, update.Body.String())
	}

	next := doDLNATestRequest(t, handler, "SetNextAVTransportURI", `<u:SetNextAVTransportURI xmlns:u="urn:schemas-upnp-org:service:AVTransport:1"><InstanceID>0</InstanceID><NextURI>https://example.com/next.mp4</NextURI><NextURIMetaData><DIDL-Lite><item><title>Next Video</title></item></DIDL-Lite></NextURIMetaData></u:SetNextAVTransportURI>`)
	if next.Code != http.StatusOK {
		t.Fatalf("set next status=%d body=%s", next.Code, next.Body.String())
	}

	media := doDLNATestRequest(t, handler, "GetMediaInfo", `<u:GetMediaInfo xmlns:u="urn:schemas-upnp-org:service:AVTransport:1"><InstanceID>0</InstanceID></u:GetMediaInfo>`)
	if media.Code != http.StatusOK || !strings.Contains(media.Body.String(), "<NextURI>https://example.com/next.mp4</NextURI>") || !strings.Contains(media.Body.String(), "Next Video") {
		t.Fatalf("media info missing next uri status=%d body=%s", media.Code, media.Body.String())
	}
	actions := doDLNATestRequest(t, handler, "GetCurrentTransportActions", `<u:GetCurrentTransportActions xmlns:u="urn:schemas-upnp-org:service:AVTransport:1"><InstanceID>0</InstanceID></u:GetCurrentTransportActions>`)
	if actions.Code != http.StatusOK || !strings.Contains(actions.Body.String(), "Next") || !strings.Contains(actions.Body.String(), "Previous") {
		t.Fatalf("transport actions missing queue controls status=%d body=%s", actions.Code, actions.Body.String())
	}

	playNext := doDLNATestRequest(t, handler, "Next", `<u:Next xmlns:u="urn:schemas-upnp-org:service:AVTransport:1"><InstanceID>0</InstanceID></u:Next>`)
	if playNext.Code != http.StatusOK {
		t.Fatalf("next status=%d body=%s", playNext.Code, playNext.Body.String())
	}
	current := application.currentCastStatus()
	if current.URL != "https://example.com/next.mp4" || current.Source != "DLNA" {
		t.Fatalf("next did not start queued cast: %+v", current)
	}
	if !current.CanPrevious {
		t.Fatalf("next should expose previous history: %+v", current)
	}
	if len(application.currentCastQueue().Items) != 0 {
		t.Fatalf("queue should be empty after next: %+v", application.currentCastQueue())
	}
	previous := doDLNATestRequest(t, handler, "Previous", `<u:Previous xmlns:u="urn:schemas-upnp-org:service:AVTransport:1"><InstanceID>0</InstanceID></u:Previous>`)
	if previous.Code != http.StatusOK {
		t.Fatalf("previous status=%d body=%s", previous.Code, previous.Body.String())
	}
	current = application.currentCastStatus()
	if current.URL != "https://example.com/current.mp4" || current.Title != "Current Video" || current.CanPrevious {
		t.Fatalf("previous should return to prior cast and consume history: %+v", current)
	}
}

func TestDLNARenderingControlVolumeAndMuteState(t *testing.T) {
	t.Parallel()

	executor := &recordingExecutor{}
	application := newMacroTestApp(t, executor)
	handler := application.Routes()

	initialVolume := doDLNARenderingTestRequest(t, handler, "GetVolume", `<u:GetVolume xmlns:u="urn:schemas-upnp-org:service:RenderingControl:1"><InstanceID>0</InstanceID><Channel>Master</Channel></u:GetVolume>`)
	if initialVolume.Code != http.StatusOK || !strings.Contains(initialVolume.Body.String(), "<CurrentVolume>50</CurrentVolume>") {
		t.Fatalf("initial volume status=%d body=%s", initialVolume.Code, initialVolume.Body.String())
	}

	setVolume := doDLNARenderingTestRequest(t, handler, "SetVolume", `<u:SetVolume xmlns:u="urn:schemas-upnp-org:service:RenderingControl:1"><InstanceID>0</InstanceID><Channel>Master</Channel><DesiredVolume>65</DesiredVolume></u:SetVolume>`)
	if setVolume.Code != http.StatusOK {
		t.Fatalf("set volume status=%d body=%s", setVolume.Code, setVolume.Body.String())
	}
	updatedVolume := doDLNARenderingTestRequest(t, handler, "GetVolume", `<u:GetVolume xmlns:u="urn:schemas-upnp-org:service:RenderingControl:1"><InstanceID>0</InstanceID><Channel>Master</Channel></u:GetVolume>`)
	if updatedVolume.Code != http.StatusOK || !strings.Contains(updatedVolume.Body.String(), "<CurrentVolume>65</CurrentVolume>") {
		t.Fatalf("updated volume status=%d body=%s", updatedVolume.Code, updatedVolume.Body.String())
	}

	setMute := doDLNARenderingTestRequest(t, handler, "SetMute", `<u:SetMute xmlns:u="urn:schemas-upnp-org:service:RenderingControl:1"><InstanceID>0</InstanceID><Channel>Master</Channel><DesiredMute>1</DesiredMute></u:SetMute>`)
	if setMute.Code != http.StatusOK {
		t.Fatalf("set mute status=%d body=%s", setMute.Code, setMute.Body.String())
	}
	muteState := doDLNARenderingTestRequest(t, handler, "GetMute", `<u:GetMute xmlns:u="urn:schemas-upnp-org:service:RenderingControl:1"><InstanceID>0</InstanceID><Channel>Master</Channel></u:GetMute>`)
	if muteState.Code != http.StatusOK || !strings.Contains(muteState.Body.String(), "<CurrentMute>1</CurrentMute>") {
		t.Fatalf("mute state status=%d body=%s", muteState.Code, muteState.Body.String())
	}
	clearMute := doDLNARenderingTestRequest(t, handler, "SetMute", `<u:SetMute xmlns:u="urn:schemas-upnp-org:service:RenderingControl:1"><InstanceID>0</InstanceID><Channel>Master</Channel><DesiredMute>0</DesiredMute></u:SetMute>`)
	if clearMute.Code != http.StatusOK {
		t.Fatalf("clear mute status=%d body=%s", clearMute.Code, clearMute.Body.String())
	}
	executor.assertCalls(t, []string{
		"media:volume_up",
		"media:volume_up",
		"media:volume_up",
		"media:mute",
		"media:mute",
	})
}

func TestDIALAppLaunchStartsCast(t *testing.T) {
	t.Parallel()

	application := newCastTestApp(t)
	handler := application.Routes()
	if !supportsSSDPType(dialServiceType) {
		t.Fatal("DIAL SSDP service type should be discoverable")
	}

	description := doCastTestRequest(t, handler, http.MethodGet, "/dial/description.xml", nil)
	if description.Code != http.StatusOK {
		t.Fatalf("description status=%d body=%s", description.Code, description.Body.String())
	}
	if !strings.Contains(description.Body.String(), "urn:dial-multiscreen-org:device:dial:1") {
		t.Fatalf("description missing DIAL device type: %s", description.Body.String())
	}
	if !strings.Contains(description.Body.String(), "<UDN>uuid:"+application.dialUUID+"</UDN>") || strings.Contains(description.Body.String(), "<UDN>uuid:"+application.dlnaUUID+"</UDN>") {
		t.Fatalf("DIAL description should use independent DIAL UUID: %s", description.Body.String())
	}

	apps := doCastTestRequest(t, handler, http.MethodGet, "/dial/apps", nil)
	if apps.Code != http.StatusOK {
		t.Fatalf("apps status=%d body=%s", apps.Code, apps.Body.String())
	}
	if !strings.Contains(apps.Body.String(), "<name>CAATV</name>") || !strings.Contains(apps.Body.String(), "<state>stopped</state>") {
		t.Fatalf("apps response missing stopped CAATV app: %s", apps.Body.String())
	}

	launch := doCastTestRequest(t, handler, http.MethodPost, "/dial/apps/CAATV?url=https%3A%2F%2Fexample.com%2Fdial.mp4&title=DIAL%20Video", nil)
	if launch.Code != http.StatusCreated {
		t.Fatalf("launch status=%d body=%s", launch.Code, launch.Body.String())
	}
	if location := launch.Header().Get("Location"); location != "/dial/apps/CAATV/run" {
		t.Fatalf("unexpected DIAL run location: %s", location)
	}
	status := application.currentCastStatus()
	if !status.Active || status.Source != "DIAL" || status.URL != "https://example.com/dial.mp4" || status.Title != "DIAL Video" {
		t.Fatalf("DIAL launch did not start cast: %+v", status)
	}

	app := doCastTestRequest(t, handler, http.MethodGet, "/dial/apps/CAATV", nil)
	if app.Code != http.StatusOK || !strings.Contains(app.Body.String(), "<state>running</state>") || !strings.Contains(app.Body.String(), "https://example.com/dial.mp4") {
		t.Fatalf("app status missing running cast: status=%d body=%s", app.Code, app.Body.String())
	}

	stop := doCastTestRequest(t, handler, http.MethodDelete, "/dial/apps/CAATV", nil)
	if stop.Code != http.StatusOK {
		t.Fatalf("stop status=%d body=%s", stop.Code, stop.Body.String())
	}
	if current := application.currentCastStatus(); current.Active {
		t.Fatalf("DIAL delete should stop cast: %+v", current)
	}
}

func TestCastProbeExtractsPageMediaMetadata(t *testing.T) {
	mediaPath := "/media/master.m3u8"
	withCastProbeClient(t, roundTripFunc(func(r *http.Request) (*http.Response, error) {
		response := &http.Response{
			StatusCode: http.StatusOK,
			Header:     http.Header{},
			Request:    r,
		}
		switch r.URL.Path {
		case "/watch/123":
			response.Header.Set("Content-Type", "text/html; charset=utf-8")
			response.Body = io.NopCloser(strings.NewReader(`<!doctype html><html><head>
				<title>Fallback Title</title>
				<meta property="og:title" content="Probe Video">
				<meta property="og:video:secure_url" content="` + mediaPath + `">
				<link rel="preload" as="video" href="/media/backup.mp4" type="video/mp4">
				<script type="application/ld+json">{"@type":"VideoObject","name":"JSON Video","contentUrl":"/media/json.webm"}</script>
				<script>window.__playinfo__={"url":"https:\/\/cdn.probe.test\/inline\/episode.m3u8\u003Ftoken\u003Dabc\u0026quality=1080"}</script>
			</head><body><video src="/media/player.mp4"></video></body></html>`))
		case mediaPath:
			response.Header.Set("Content-Type", "application/vnd.apple.mpegurl")
			response.Body = io.NopCloser(strings.NewReader("#EXTM3U\n"))
		default:
			response.StatusCode = http.StatusNotFound
			response.Body = io.NopCloser(strings.NewReader("not found"))
		}
		return response, nil
	}))

	application := newCastTestApp(t)
	handler := application.Routes()
	probe := doCastTestRequest(t, handler, http.MethodPost, "/api/cast/probe", map[string]any{
		"url": "https://probe.test/watch/123",
	})
	if probe.Code != http.StatusOK {
		t.Fatalf("probe status=%d body=%s", probe.Code, probe.Body.String())
	}
	var result CastProbeResponse
	decodeCastTestJSON(t, probe.Body, &result)
	if result.URL != "https://probe.test"+mediaPath || result.SourceURL != "https://probe.test/watch/123" {
		t.Fatalf("probe did not resolve media url: %+v", result)
	}
	if result.Title != "Probe Video" || result.Mode != "media" || !result.Castable {
		t.Fatalf("unexpected probe metadata: %+v", result)
	}
	if len(result.Candidates) < 4 {
		t.Fatalf("expected multiple media candidates, got %+v", result.Candidates)
	}
	if result.Candidates[0].URL != "https://probe.test"+mediaPath || result.Candidates[0].Mode != "media" {
		t.Fatalf("unexpected first candidate: %+v", result.Candidates[0])
	}
	foundScriptCandidate := false
	for _, candidate := range result.Candidates {
		if candidate.URL == "https://cdn.probe.test/inline/episode.m3u8?token=abc&quality=1080" && candidate.Type == "script" {
			foundScriptCandidate = true
			break
		}
	}
	if !foundScriptCandidate {
		t.Fatalf("script media candidate missing: %+v", result.Candidates)
	}
}

func TestCastProbeExtractsBilibiliPageCandidates(t *testing.T) {
	withCastProbeClient(t, roundTripFunc(func(r *http.Request) (*http.Response, error) {
		response := &http.Response{
			StatusCode: http.StatusOK,
			Header:     http.Header{},
			Request:    r,
			Body: io.NopCloser(strings.NewReader(`<!doctype html><html><head>
				<title>Bilibili Test</title>
				<meta property="og:title" content="Bilibili Test Video">
				<script>window.__INITIAL_STATE__={"videoData":{"title":"Bilibili Test Video","pages":[{"cid":1,"page":1,"part":"开场"},{"cid":2,"page":2,"part":"正片"},{"cid":3,"page":3,"part":"花絮"}]}}</script>
			</head><body></body></html>`)),
		}
		response.Header.Set("Content-Type", "text/html; charset=utf-8")
		return response, nil
	}))

	result, err := probeCastURL(context.Background(), "https://www.bilibili.com/video/BV1xx411c7mD?p=1&vd_source=tracking")
	if err != nil {
		t.Fatalf("probe: %v", err)
	}
	if result.Mode != "page" || result.Reason != "从页面发现网页候选" {
		t.Fatalf("unexpected bilibili probe status: %+v", result)
	}
	if result.Title != "Bilibili Test Video" || len(result.Candidates) != 3 {
		t.Fatalf("unexpected bilibili candidates: %+v", result)
	}
	if result.Candidates[1].URL != "https://www.bilibili.com/video/BV1xx411c7mD?p=2" || result.Candidates[1].Mode != "page" || result.Candidates[1].Type != "Bilibili 分 P" {
		t.Fatalf("unexpected second bilibili candidate: %+v", result.Candidates[1])
	}
	if !strings.Contains(result.Candidates[1].Title, "P2 正片") {
		t.Fatalf("unexpected bilibili candidate title: %s", result.Candidates[1].Title)
	}
}

func TestCastProbeExtractsYouTubePlaylistCandidates(t *testing.T) {
	withCastProbeClient(t, roundTripFunc(func(r *http.Request) (*http.Response, error) {
		response := &http.Response{
			StatusCode: http.StatusOK,
			Header:     http.Header{},
			Request:    r,
			Body: io.NopCloser(strings.NewReader(`<!doctype html><html><head>
				<title>YouTube Playlist</title>
				<meta property="og:title" content="YouTube Playlist">
				<script>var ytInitialData={"contents":{"playlistPanelVideoRenderer":{"videoId":"abc123_DEF-0","title":{"simpleText":"Opening"},"index":{"simpleText":"1"}}},"next":{"playlistPanelVideoRenderer":{"videoId":"def456_GHI-1","title":{"runs":[{"text":"Main "},{"text":"Episode"}]},"navigationEndpoint":{"watchEndpoint":{"videoId":"def456_GHI-1","index":2}}}}};</script>
			</head><body></body></html>`)),
		}
		response.Header.Set("Content-Type", "text/html; charset=utf-8")
		return response, nil
	}))

	result, err := probeCastURL(context.Background(), "https://www.youtube.com/watch?v=abc123_DEF-0&list=PLdemo&si=tracking")
	if err != nil {
		t.Fatalf("probe: %v", err)
	}
	if result.Mode != "page" || result.Reason != "从页面发现网页候选" {
		t.Fatalf("unexpected youtube probe status: %+v", result)
	}
	if result.Title != "YouTube Playlist" || len(result.Candidates) != 2 {
		t.Fatalf("unexpected youtube candidates: %+v", result)
	}
	second := result.Candidates[1]
	if second.Mode != "page" || second.Type != "YouTube 播放列表" || !strings.Contains(second.URL, "v=def456_GHI-1") || !strings.Contains(second.URL, "list=PLdemo") || !strings.Contains(second.URL, "index=2") {
		t.Fatalf("unexpected second youtube candidate: %+v", second)
	}
	if second.Title != "2. Main Episode" {
		t.Fatalf("unexpected youtube candidate title: %s", second.Title)
	}
}

func TestCastProbeExtractsGenericEpisodeLinks(t *testing.T) {
	withCastProbeClient(t, roundTripFunc(func(r *http.Request) (*http.Response, error) {
		response := &http.Response{
			StatusCode: http.StatusOK,
			Header:     http.Header{},
			Request:    r,
			Body: io.NopCloser(strings.NewReader(`<!doctype html><html><head>
				<title>Generic Episodes</title>
				<meta property="og:title" content="Generic Drama">
			</head><body>
				<a href="/v_abc.html" title="第 1 集 开场">第一集</a>
				<a href="/v_def.html" aria-label="第 2 集 正片">第二集</a>
				<a href="/home">首页</a>
				<a href="https://other.example.com/v_out.html" title="第 3 集 外站">外站</a>
			</body></html>`)),
		}
		response.Header.Set("Content-Type", "text/html; charset=utf-8")
		return response, nil
	}))

	result, err := probeCastURL(context.Background(), "https://www.iqiyi.com/a_demo.html")
	if err != nil {
		t.Fatalf("probe: %v", err)
	}
	if result.Mode != "page" || result.Reason != "从页面发现网页候选" {
		t.Fatalf("unexpected generic episode probe status: %+v", result)
	}
	if len(result.Candidates) != 2 {
		t.Fatalf("unexpected generic episode candidates: %+v", result.Candidates)
	}
	if result.Candidates[1].URL != "https://www.iqiyi.com/v_def.html" || result.Candidates[1].Type != "剧集链接" || result.Candidates[1].Mode != "page" {
		t.Fatalf("unexpected second generic candidate: %+v", result.Candidates[1])
	}
}

func TestCastProbeDetectsDirectMedia(t *testing.T) {
	withCastProbeClient(t, roundTripFunc(func(r *http.Request) (*http.Response, error) {
		header := http.Header{}
		header.Set("Content-Type", "video/mp4")
		header.Set("Content-Disposition", `inline; filename="movie.mp4"`)
		return &http.Response{
			StatusCode: http.StatusOK,
			Header:     header,
			Body:       io.NopCloser(strings.NewReader("video")),
			Request:    r,
		}, nil
	}))

	result, err := probeCastURL(context.Background(), "https://probe.test/movie")
	if err != nil {
		t.Fatalf("probe: %v", err)
	}
	if result.Mode != "media" || result.ContentType != "video/mp4" || result.Title != "movie.mp4" {
		t.Fatalf("unexpected media probe: %+v", result)
	}
	if len(result.Candidates) != 1 || result.Candidates[0].URL != "https://probe.test/movie" {
		t.Fatalf("direct media candidate missing: %+v", result.Candidates)
	}
}

func TestCastHandoffDisplayUpdatesReceiverDisplay(t *testing.T) {
	t.Parallel()

	application := newCastTestApp(t)
	handler := application.Routes()

	start := doCastTestRequest(t, handler, http.MethodPost, "/api/cast/start", map[string]any{
		"url":   "https://example.com/watch",
		"title": "Example Page",
	})
	if start.Code != http.StatusOK {
		t.Fatalf("start status=%d body=%s", start.Code, start.Body.String())
	}

	handoff := doCastTestRequest(t, handler, http.MethodPost, "/api/cast/control", map[string]any{
		"action":   "handoff_display",
		"targetId": "display-2",
	})
	if handoff.Code != http.StatusOK {
		t.Fatalf("handoff status=%d body=%s", handoff.Code, handoff.Body.String())
	}
	var status CastStatus
	decodeCastTestJSON(t, handoff.Body, &status)
	if status.Command != "handoff_display" || status.ReceiverDisplayID != "display-2" {
		t.Fatalf("unexpected handoff status: %+v", status)
	}
	if !strings.Contains(status.ReceiverDisplayName, "E2") {
		t.Fatalf("receiver display name should include E2: %+v", status)
	}
}

func TestCastStartWithReceiverDisplayMovesReceiver(t *testing.T) {
	t.Parallel()

	executor := &recordingExecutor{}
	application := newMacroTestApp(t, executor)
	handler := application.Routes()

	start := doCastTestRequest(t, handler, http.MethodPost, "/api/cast/start", map[string]any{
		"url":               "https://example.com/movie.mp4",
		"title":             "Targeted Movie",
		"receiverDisplayId": "display-1",
	})
	if start.Code != http.StatusOK {
		t.Fatalf("start status=%d body=%s", start.Code, start.Body.String())
	}
	var status CastStatus
	decodeCastTestJSON(t, start.Body, &status)
	if status.Command != "handoff_display" || status.ReceiverDisplayID != "display-1" || !strings.Contains(status.ReceiverDisplayName, "E1") {
		t.Fatalf("expected start to move receiver to E1: %+v", status)
	}
	executor.assertCalls(t, []string{"tv:cast-receiver:f11", "system:window_move_display_display-1"})
}

func TestCastQueuePlayWithReceiverDisplayMovesReceiver(t *testing.T) {
	t.Parallel()

	executor := &recordingExecutor{}
	application := newMacroTestApp(t, executor)
	handler := application.Routes()

	queue := doCastTestRequest(t, handler, http.MethodPost, "/api/cast/queue", map[string]any{
		"url":               "https://example.com/queued.mp4",
		"title":             "Queued Target",
		"receiverDisplayId": "display-1",
	})
	if queue.Code != http.StatusOK {
		t.Fatalf("queue status=%d body=%s", queue.Code, queue.Body.String())
	}
	next := doCastTestRequest(t, handler, http.MethodPost, "/api/cast/queue/next", nil)
	if next.Code != http.StatusOK {
		t.Fatalf("next status=%d body=%s", next.Code, next.Body.String())
	}
	var played CastQueuePlayResponse
	decodeCastTestJSON(t, next.Body, &played)
	if played.Cast.ReceiverDisplayID != "display-1" || !strings.Contains(played.Cast.ReceiverDisplayName, "E1") {
		t.Fatalf("expected queued cast to move receiver to E1: %+v", played.Cast)
	}
	executor.assertCalls(t, []string{"tv:cast-receiver:f11", "system:window_move_display_display-1"})
}

func TestCastControlPreviousReturnsToPriorCast(t *testing.T) {
	t.Parallel()

	application := newCastTestApp(t)
	handler := application.Routes()

	first := doCastTestRequest(t, handler, http.MethodPost, "/api/cast/start", map[string]any{
		"url":   "https://example.com/first.mp4",
		"title": "First",
	})
	if first.Code != http.StatusOK {
		t.Fatalf("first status=%d body=%s", first.Code, first.Body.String())
	}
	second := doCastTestRequest(t, handler, http.MethodPost, "/api/cast/start", map[string]any{
		"url":   "https://example.com/second.mp4",
		"title": "Second",
	})
	if second.Code != http.StatusOK {
		t.Fatalf("second status=%d body=%s", second.Code, second.Body.String())
	}
	var status CastStatus
	decodeCastTestJSON(t, second.Body, &status)
	if !status.CanPrevious {
		t.Fatalf("second cast should expose previous history: %+v", status)
	}

	previous := doCastTestRequest(t, handler, http.MethodPost, "/api/cast/control", map[string]any{
		"action": "previous",
	})
	if previous.Code != http.StatusOK {
		t.Fatalf("previous status=%d body=%s", previous.Code, previous.Body.String())
	}
	var previousStatus CastStatus
	decodeCastTestJSON(t, previous.Body, &previousStatus)
	if previousStatus.URL != "https://example.com/first.mp4" || previousStatus.Title != "First" || previousStatus.CanPrevious {
		t.Fatalf("previous should return to first cast and consume history: %+v", previousStatus)
	}
}

func TestCastControlQueueNextPlaysQueuedItem(t *testing.T) {
	t.Parallel()

	application := newCastTestApp(t)
	handler := application.Routes()

	queue := doCastTestRequest(t, handler, http.MethodPost, "/api/cast/queue", map[string]any{
		"url":   "https://example.com/queued.mp4",
		"title": "Queued",
	})
	if queue.Code != http.StatusOK {
		t.Fatalf("queue status=%d body=%s", queue.Code, queue.Body.String())
	}

	control := doCastTestRequest(t, handler, http.MethodPost, "/api/cast/control", map[string]any{
		"action": "queue_next",
	})
	if control.Code != http.StatusOK {
		t.Fatalf("queue_next status=%d body=%s", control.Code, control.Body.String())
	}
	var status CastStatus
	decodeCastTestJSON(t, control.Body, &status)
	if !status.Active || status.URL != "https://example.com/queued.mp4" || status.Title != "Queued" {
		t.Fatalf("queue_next should play queued item: %+v", status)
	}
	if remaining := application.currentCastQueue(); len(remaining.Items) != 0 {
		t.Fatalf("queue should be empty after queue_next: %+v", remaining)
	}
}

func TestCastControlNextEpisodeFallsBackToQueue(t *testing.T) {
	t.Parallel()

	application := newCastTestApp(t)
	handler := application.Routes()

	start := doCastTestRequest(t, handler, http.MethodPost, "/api/cast/start", map[string]any{
		"url":   "https://example.com/current.mp4",
		"title": "Current",
	})
	if start.Code != http.StatusOK {
		t.Fatalf("start status=%d body=%s", start.Code, start.Body.String())
	}
	queue := doCastTestRequest(t, handler, http.MethodPost, "/api/cast/queue", map[string]any{
		"url":   "https://example.com/next.mp4",
		"title": "Next",
	})
	if queue.Code != http.StatusOK {
		t.Fatalf("queue status=%d body=%s", queue.Code, queue.Body.String())
	}

	control := doCastTestRequest(t, handler, http.MethodPost, "/api/cast/control", map[string]any{
		"action": "next_episode",
	})
	if control.Code != http.StatusOK {
		t.Fatalf("next_episode status=%d body=%s", control.Code, control.Body.String())
	}
	var status CastStatus
	decodeCastTestJSON(t, control.Body, &status)
	if !status.Active || status.URL != "https://example.com/next.mp4" || status.Title != "Next" {
		t.Fatalf("next_episode should play queued item without browser source: %+v", status)
	}
	if remaining := application.currentCastQueue(); len(remaining.Items) != 0 {
		t.Fatalf("queue should be empty after next_episode: %+v", remaining)
	}
}

func TestCastControlPrevEpisodeUsesPreviousForMedia(t *testing.T) {
	t.Parallel()

	application := newCastTestApp(t)
	handler := application.Routes()

	first := doCastTestRequest(t, handler, http.MethodPost, "/api/cast/start", map[string]any{
		"url":   "https://example.com/first.mp4",
		"title": "First",
	})
	if first.Code != http.StatusOK {
		t.Fatalf("first status=%d body=%s", first.Code, first.Body.String())
	}
	second := doCastTestRequest(t, handler, http.MethodPost, "/api/cast/start", map[string]any{
		"url":   "https://example.com/second.mp4",
		"title": "Second",
	})
	if second.Code != http.StatusOK {
		t.Fatalf("second status=%d body=%s", second.Code, second.Body.String())
	}

	previous := doCastTestRequest(t, handler, http.MethodPost, "/api/cast/control", map[string]any{
		"action": "prev_episode",
	})
	if previous.Code != http.StatusOK {
		t.Fatalf("prev_episode status=%d body=%s", previous.Code, previous.Body.String())
	}
	var status CastStatus
	decodeCastTestJSON(t, previous.Body, &status)
	if status.URL != "https://example.com/first.mp4" || status.Title != "First" || status.CanPrevious {
		t.Fatalf("prev_episode should return to previous cast for media: %+v", status)
	}
}

func TestCastQueueClearEmptiesHostQueue(t *testing.T) {
	t.Parallel()

	application := newCastTestApp(t)
	handler := application.Routes()

	for _, item := range []struct {
		url   string
		title string
	}{
		{url: "https://example.com/first.mp4", title: "First"},
		{url: "https://example.com/second.mp4", title: "Second"},
	} {
		response := doCastTestRequest(t, handler, http.MethodPost, "/api/cast/queue", map[string]any{
			"url":   item.url,
			"title": item.title,
		})
		if response.Code != http.StatusOK {
			t.Fatalf("queue %s status=%d body=%s", item.title, response.Code, response.Body.String())
		}
	}

	clear := doCastTestRequest(t, handler, http.MethodPost, "/api/cast/queue/clear", nil)
	if clear.Code != http.StatusOK {
		t.Fatalf("clear status=%d body=%s", clear.Code, clear.Body.String())
	}
	var queue CastQueueResponse
	decodeCastTestJSON(t, clear.Body, &queue)
	if len(queue.Items) != 0 {
		t.Fatalf("queue should be empty after clear: %+v", queue)
	}
	if current := application.currentCastQueue(); len(current.Items) != 0 {
		t.Fatalf("current queue should be empty after clear: %+v", current)
	}

	next := doCastTestRequest(t, handler, http.MethodPost, "/api/cast/queue/next", nil)
	if next.Code != http.StatusBadRequest {
		t.Fatalf("next after clear status=%d body=%s", next.Code, next.Body.String())
	}
}

func TestCastQueueReorderMovesItems(t *testing.T) {
	t.Parallel()

	application := newCastTestApp(t)
	handler := application.Routes()

	var queue CastQueueResponse
	for _, item := range []struct {
		url   string
		title string
	}{
		{url: "https://example.com/first.mp4", title: "First"},
		{url: "https://example.com/second.mp4", title: "Second"},
		{url: "https://example.com/third.mp4", title: "Third"},
	} {
		response := doCastTestRequest(t, handler, http.MethodPost, "/api/cast/queue", map[string]any{
			"url":   item.url,
			"title": item.title,
		})
		if response.Code != http.StatusOK {
			t.Fatalf("queue %s status=%d body=%s", item.title, response.Code, response.Body.String())
		}
		decodeCastTestJSON(t, response.Body, &queue)
	}
	if len(queue.Items) != 3 {
		t.Fatalf("unexpected initial queue: %+v", queue)
	}

	reorder := doCastTestRequest(t, handler, http.MethodPost, "/api/cast/queue/reorder", map[string]any{
		"ids": []string{queue.Items[2].ID, queue.Items[0].ID, queue.Items[1].ID},
	})
	if reorder.Code != http.StatusOK {
		t.Fatalf("reorder status=%d body=%s", reorder.Code, reorder.Body.String())
	}
	decodeCastTestJSON(t, reorder.Body, &queue)
	if len(queue.Items) != 3 || queue.Items[0].Title != "Third" || queue.Items[1].Title != "First" || queue.Items[2].Title != "Second" {
		t.Fatalf("unexpected reordered queue: %+v", queue)
	}

	next := doCastTestRequest(t, handler, http.MethodPost, "/api/cast/queue/next", nil)
	if next.Code != http.StatusOK {
		t.Fatalf("next status=%d body=%s", next.Code, next.Body.String())
	}
	var played CastQueuePlayResponse
	decodeCastTestJSON(t, next.Body, &played)
	if played.Cast.Title != "Third" {
		t.Fatalf("reordered first item should play next: %+v", played)
	}
}

func TestCastQueueShuffleChangesOrderAndSharedUndoRestores(t *testing.T) {
	t.Parallel()

	application := newCastTestApp(t)
	handler := application.Routes()
	var queue CastQueueResponse
	for _, title := range []string{"First", "Second", "Third", "Fourth"} {
		response := doCastTestRequest(t, handler, http.MethodPost, "/api/cast/queue", map[string]any{
			"url": "https://example.com/" + strings.ToLower(title) + ".mp4", "title": title,
		})
		if response.Code != http.StatusOK {
			t.Fatalf("queue %s status=%d body=%s", title, response.Code, response.Body.String())
		}
		decodeCastTestJSON(t, response.Body, &queue)
	}
	original := []string{"First", "Second", "Third", "Fourth"}
	shuffle := doCastTestRequest(t, handler, http.MethodPost, "/api/cast/queue/shuffle", nil)
	if shuffle.Code != http.StatusOK {
		t.Fatalf("shuffle status=%d body=%s", shuffle.Code, shuffle.Body.String())
	}
	decodeCastTestJSON(t, shuffle.Body, &queue)
	shuffled := make([]string, len(queue.Items))
	seen := make(map[string]bool, len(queue.Items))
	for index, item := range queue.Items {
		shuffled[index] = item.Title
		seen[item.Title] = true
	}
	if slices.Equal(shuffled, original) {
		t.Fatalf("shuffle kept original order: %v", shuffled)
	}
	for _, title := range original {
		if !seen[title] {
			t.Fatalf("shuffle lost %s: %v", title, shuffled)
		}
	}
	if queue.LastChange == nil || queue.LastChange.Action != "打乱待播" || queue.LastChange.ItemTitle != "4 条内容" || !queue.LastChange.UndoAvailable {
		t.Fatalf("shuffle change=%+v", queue.LastChange)
	}
	undo := doCastTestRequest(t, handler, http.MethodPost, "/api/cast/queue/undo", map[string]any{"revision": queue.Revision})
	if undo.Code != http.StatusOK {
		t.Fatalf("undo shuffle status=%d body=%s", undo.Code, undo.Body.String())
	}
	decodeCastTestJSON(t, undo.Body, &queue)
	restored := make([]string, len(queue.Items))
	for index, item := range queue.Items {
		restored[index] = item.Title
	}
	if !slices.Equal(restored, original) {
		t.Fatalf("undo shuffle order=%v", restored)
	}
}

func TestCastQueueShuffleRequiresTwoItemsWithoutChangingRevision(t *testing.T) {
	t.Parallel()

	application := newCastTestApp(t)
	handler := application.Routes()
	for _, title := range []string{"", "Only"} {
		if title != "" {
			response := doCastTestRequest(t, handler, http.MethodPost, "/api/cast/queue", map[string]any{
				"url": "https://example.com/only.mp4", "title": title,
			})
			if response.Code != http.StatusOK {
				t.Fatalf("queue only status=%d body=%s", response.Code, response.Body.String())
			}
		}
		before := application.currentCastQueue()
		shuffle := doCastTestRequest(t, handler, http.MethodPost, "/api/cast/queue/shuffle", nil)
		if shuffle.Code != http.StatusBadRequest {
			t.Fatalf("shuffle %q status=%d body=%s", title, shuffle.Code, shuffle.Body.String())
		}
		after := application.currentCastQueue()
		if after.Revision != before.Revision || len(after.Items) != len(before.Items) {
			t.Fatalf("failed shuffle changed queue: before=%+v after=%+v", before, after)
		}
	}
}

func TestCastQueueMoveUpdatesOneItemAtomically(t *testing.T) {
	t.Parallel()

	application := newCastTestApp(t)
	handler := application.Routes()
	var queue CastQueueResponse
	for _, title := range []string{"First", "Second", "Third"} {
		response := doCastTestRequest(t, handler, http.MethodPost, "/api/cast/queue", map[string]any{
			"url": "https://example.com/" + strings.ToLower(title) + ".mp4", "title": title,
		})
		if response.Code != http.StatusOK {
			t.Fatalf("queue %s status=%d body=%s", title, response.Code, response.Body.String())
		}
		decodeCastTestJSON(t, response.Body, &queue)
	}

	move := func(id string, action string) {
		t.Helper()
		response := doCastTestRequest(t, handler, http.MethodPost, "/api/cast/queue/move", map[string]any{"id": id, "action": action})
		if response.Code != http.StatusOK {
			t.Fatalf("move %s status=%d body=%s", action, response.Code, response.Body.String())
		}
		decodeCastTestJSON(t, response.Body, &queue)
	}
	thirdID := queue.Items[2].ID
	move(thirdID, "first")
	if got := []string{queue.Items[0].Title, queue.Items[1].Title, queue.Items[2].Title}; !slices.Equal(got, []string{"Third", "First", "Second"}) {
		t.Fatalf("move first=%v", got)
	}
	move(thirdID, "down")
	move(thirdID, "up")
	if got := []string{queue.Items[0].Title, queue.Items[1].Title, queue.Items[2].Title}; !slices.Equal(got, []string{"Third", "First", "Second"}) {
		t.Fatalf("move down/up=%v", got)
	}
	position := doCastTestRequest(t, handler, http.MethodPost, "/api/cast/queue/move", map[string]any{"id": thirdID, "action": "position", "index": 2})
	if position.Code != http.StatusOK {
		t.Fatalf("move position status=%d body=%s", position.Code, position.Body.String())
	}
	decodeCastTestJSON(t, position.Body, &queue)
	if got := []string{queue.Items[0].Title, queue.Items[1].Title, queue.Items[2].Title}; !slices.Equal(got, []string{"First", "Second", "Third"}) {
		t.Fatalf("move position=%v", got)
	}
	if queue.LastChange == nil || queue.LastChange.Action != "移到第 3 条" {
		t.Fatalf("move position change=%+v", queue.LastChange)
	}

	boundary := doCastTestRequest(t, handler, http.MethodPost, "/api/cast/queue/move", map[string]any{"id": thirdID, "action": "down"})
	if boundary.Code != http.StatusOK {
		t.Fatalf("boundary move status=%d body=%s", boundary.Code, boundary.Body.String())
	}
	missingPosition := doCastTestRequest(t, handler, http.MethodPost, "/api/cast/queue/move", map[string]any{"id": thirdID, "action": "position"})
	if missingPosition.Code != http.StatusBadRequest {
		t.Fatalf("missing position status=%d body=%s", missingPosition.Code, missingPosition.Body.String())
	}
	stalePosition := doCastTestRequest(t, handler, http.MethodPost, "/api/cast/queue/move", map[string]any{"id": thirdID, "action": "position", "index": 8})
	if stalePosition.Code != http.StatusBadRequest {
		t.Fatalf("stale position status=%d body=%s", stalePosition.Code, stalePosition.Body.String())
	}
	invalid := doCastTestRequest(t, handler, http.MethodPost, "/api/cast/queue/move", map[string]any{"id": thirdID, "action": "sideways"})
	if invalid.Code != http.StatusBadRequest {
		t.Fatalf("invalid move status=%d body=%s", invalid.Code, invalid.Body.String())
	}
}

func TestCastQueueBatchUpdatesAtomicallyAndPreservesOrder(t *testing.T) {
	t.Parallel()

	application := newCastTestApp(t)
	handler := application.Routes()
	var queue CastQueueResponse
	for _, title := range []string{"First", "Second", "Third", "Fourth", "Fifth"} {
		response := doCastTestRequest(t, handler, http.MethodPost, "/api/cast/queue", map[string]any{
			"url": "https://example.com/batch-" + strings.ToLower(title) + ".mp4", "title": title,
		})
		if response.Code != http.StatusOK {
			t.Fatalf("queue %s status=%d body=%s", title, response.Code, response.Body.String())
		}
		decodeCastTestJSON(t, response.Body, &queue)
	}
	ids := make(map[string]string, len(queue.Items))
	for _, item := range queue.Items {
		ids[item.Title] = item.ID
	}

	batch := func(action string, selected ...string) *httptest.ResponseRecorder {
		t.Helper()
		response := doCastTestRequest(t, handler, http.MethodPost, "/api/cast/queue/batch", map[string]any{"ids": selected, "action": action})
		if response.Code == http.StatusOK {
			decodeCastTestJSON(t, response.Body, &queue)
		}
		return response
	}
	assertOrder := func(want ...string) {
		t.Helper()
		got := make([]string, len(queue.Items))
		for index, item := range queue.Items {
			got[index] = item.Title
		}
		if !slices.Equal(got, want) {
			t.Fatalf("queue order=%v want=%v", got, want)
		}
	}

	toNext := batch("next", ids["Fourth"], ids["Second"])
	if toNext.Code != http.StatusOK {
		t.Fatalf("batch next status=%d body=%s", toNext.Code, toNext.Body.String())
	}
	assertOrder("Second", "Fourth", "First", "Third", "Fifth")
	if queue.LastChange == nil || queue.LastChange.Action != "2 条设为接下来" || !queue.LastChange.UndoAvailable {
		t.Fatalf("batch next change=%+v", queue.LastChange)
	}

	toEnd := batch("end", ids["Second"], ids["Fourth"])
	if toEnd.Code != http.StatusOK {
		t.Fatalf("batch end status=%d body=%s", toEnd.Code, toEnd.Body.String())
	}
	assertOrder("First", "Third", "Fifth", "Second", "Fourth")

	missing := batch("remove", ids["First"], "queue-missing")
	if missing.Code != http.StatusBadRequest {
		t.Fatalf("missing batch item status=%d body=%s", missing.Code, missing.Body.String())
	}
	assertOrder("First", "Third", "Fifth", "Second", "Fourth")

	removed := batch("remove", ids["Third"], ids["Fifth"])
	if removed.Code != http.StatusOK {
		t.Fatalf("batch remove status=%d body=%s", removed.Code, removed.Body.String())
	}
	assertOrder("First", "Second", "Fourth")
	if queue.LastChange == nil || queue.LastChange.Action != "移出 2 条" {
		t.Fatalf("batch remove change=%+v", queue.LastChange)
	}
	removeRevision := queue.Revision

	undo := doCastTestRequest(t, handler, http.MethodPost, "/api/cast/queue/undo", map[string]any{"revision": removeRevision})
	if undo.Code != http.StatusOK {
		t.Fatalf("undo batch status=%d body=%s", undo.Code, undo.Body.String())
	}
	decodeCastTestJSON(t, undo.Body, &queue)
	assertOrder("First", "Third", "Fifth", "Second", "Fourth")

	for _, sample := range []map[string]any{
		{"ids": []string{}, "action": "next"},
		{"ids": []string{ids["First"], ids["First"]}, "action": "next"},
		{"ids": []string{ids["First"]}, "action": "sideways"},
	} {
		response := doCastTestRequest(t, handler, http.MethodPost, "/api/cast/queue/batch", sample)
		if response.Code != http.StatusBadRequest {
			t.Fatalf("invalid batch payload=%v status=%d body=%s", sample, response.Code, response.Body.String())
		}
	}
}

func TestCastQueuePositionAddsOrMovesWithoutDuplicates(t *testing.T) {
	t.Parallel()

	application := newCastTestApp(t)
	handler := application.Routes()
	var queue CastQueueResponse
	queueItem := func(title string, position string, startTime float64) *httptest.ResponseRecorder {
		t.Helper()
		payload := map[string]any{
			"url": "https://example.com/" + strings.ToLower(title) + ".mp4", "title": title,
		}
		if position != "" {
			payload["queuePosition"] = position
		}
		if startTime > 0 {
			payload["startTime"] = startTime
		}
		return doCastTestRequest(t, handler, http.MethodPost, "/api/cast/queue", payload)
	}
	for _, title := range []string{"First", "Second"} {
		response := queueItem(title, "", 0)
		if response.Code != http.StatusOK {
			t.Fatalf("queue %s status=%d body=%s", title, response.Code, response.Body.String())
		}
		decodeCastTestJSON(t, response.Body, &queue)
	}
	firstID := queue.Items[0].ID
	secondID := queue.Items[1].ID

	next := queueItem("Third", "next", 12)
	if next.Code != http.StatusOK {
		t.Fatalf("queue next status=%d body=%s", next.Code, next.Body.String())
	}
	decodeCastTestJSON(t, next.Body, &queue)
	thirdID := queue.Items[0].ID
	if got := []string{queue.Items[0].Title, queue.Items[1].Title, queue.Items[2].Title}; !slices.Equal(got, []string{"Third", "First", "Second"}) {
		t.Fatalf("queue next=%v", got)
	}
	if queue.Items[0].StartTime != 12 {
		t.Fatalf("queue next startTime=%v", queue.Items[0].StartTime)
	}

	moveFirst := queueItem("First", "next", 44)
	if moveFirst.Code != http.StatusOK {
		t.Fatalf("move existing next status=%d body=%s", moveFirst.Code, moveFirst.Body.String())
	}
	decodeCastTestJSON(t, moveFirst.Body, &queue)
	if got := []string{queue.Items[0].ID, queue.Items[1].ID, queue.Items[2].ID}; !slices.Equal(got, []string{firstID, thirdID, secondID}) {
		t.Fatalf("move existing next=%v", got)
	}
	if queue.Items[0].StartTime != 44 {
		t.Fatalf("move existing startTime=%v", queue.Items[0].StartTime)
	}

	moveThirdToEnd := queueItem("Third", "end", 0)
	if moveThirdToEnd.Code != http.StatusOK {
		t.Fatalf("move existing end status=%d body=%s", moveThirdToEnd.Code, moveThirdToEnd.Body.String())
	}
	decodeCastTestJSON(t, moveThirdToEnd.Body, &queue)
	if got := []string{queue.Items[0].ID, queue.Items[1].ID, queue.Items[2].ID}; !slices.Equal(got, []string{firstID, secondID, thirdID}) {
		t.Fatalf("move existing end=%v", got)
	}

	duplicate := queueItem("First", "", 0)
	if duplicate.Code != http.StatusBadRequest {
		t.Fatalf("legacy duplicate status=%d body=%s", duplicate.Code, duplicate.Body.String())
	}
	invalid := queueItem("Fourth", "middle", 0)
	if invalid.Code != http.StatusBadRequest {
		t.Fatalf("invalid position status=%d body=%s", invalid.Code, invalid.Body.String())
	}
}

func TestCastQueueTracksOriginalAdderAcrossDevices(t *testing.T) {
	t.Parallel()

	application := newCastTestApp(t)
	handler := application.Routes()
	alice, err := application.store.PairDevice("Alice 手机")
	if err != nil {
		t.Fatalf("pair Alice: %v", err)
	}
	bob, err := application.store.PairDevice("Bob 平板")
	if err != nil {
		t.Fatalf("pair Bob: %v", err)
	}

	first := doJSONTestRequest(t, handler, http.MethodPost, "/api/cast/queue", alice.Token, map[string]any{
		"url": "https://example.com/shared.mp4", "title": "Shared",
	})
	if first.Code != http.StatusOK {
		t.Fatalf("Alice queue status=%d body=%s", first.Code, first.Body.String())
	}
	var queue CastQueueResponse
	decodeCastTestJSON(t, first.Body, &queue)
	if len(queue.Items) != 1 || queue.Items[0].AddedBy != "Alice 手机" || queue.LastChange == nil || queue.LastChange.Actor != "Alice 手机" {
		t.Fatalf("Alice attribution queue=%+v change=%+v", queue.Items, queue.LastChange)
	}

	reposition := doJSONTestRequest(t, handler, http.MethodPost, "/api/cast/queue", bob.Token, map[string]any{
		"url": "https://example.com/shared.mp4", "title": "Shared", "queuePosition": "next",
	})
	if reposition.Code != http.StatusOK {
		t.Fatalf("Bob reposition status=%d body=%s", reposition.Code, reposition.Body.String())
	}
	decodeCastTestJSON(t, reposition.Body, &queue)
	if len(queue.Items) != 1 || queue.Items[0].AddedBy != "Alice 手机" || queue.LastChange == nil || queue.LastChange.Actor != "Bob 平板" {
		t.Fatalf("reposition should preserve original adder: queue=%+v change=%+v", queue.Items, queue.LastChange)
	}

	payload, err := json.Marshal(map[string]any{"url": "https://example.com/host.mp4", "title": "Host Item"})
	if err != nil {
		t.Fatalf("marshal host item: %v", err)
	}
	hostRequest := httptest.NewRequest(http.MethodPost, "/api/cast/queue", bytes.NewReader(payload))
	hostRequest.RemoteAddr = "127.0.0.1:12345"
	hostRequest.Header.Set("Content-Type", "application/json")
	hostRequest.Header.Set("X-CAATV-Client", "host")
	hostResponse := httptest.NewRecorder()
	handler.ServeHTTP(hostResponse, hostRequest)
	if hostResponse.Code != http.StatusOK {
		t.Fatalf("Host queue status=%d body=%s", hostResponse.Code, hostResponse.Body.String())
	}
	decodeCastTestJSON(t, hostResponse.Body, &queue)
	if len(queue.Items) != 2 || queue.Items[1].AddedBy != "Host Web" || queue.LastChange == nil || queue.LastChange.Actor != "Host Web" {
		t.Fatalf("Host attribution queue=%+v change=%+v", queue.Items, queue.LastChange)
	}

	invalid := doJSONTestRequest(t, handler, http.MethodPost, "/api/cast/queue", "invalid-token", map[string]any{
		"url": "https://example.com/invalid.mp4", "title": "Invalid",
	})
	if invalid.Code != http.StatusUnauthorized {
		t.Fatalf("invalid local token status=%d body=%s", invalid.Code, invalid.Body.String())
	}
}

func TestCastQueueUndoRestoresOnlyLatestSharedMutation(t *testing.T) {
	t.Parallel()

	application := newCastTestApp(t)
	handler := application.Routes()
	var queue CastQueueResponse
	for _, title := range []string{"First", "Second"} {
		response := doCastTestRequest(t, handler, http.MethodPost, "/api/cast/queue", map[string]any{
			"url": "https://example.com/" + strings.ToLower(title) + ".mp4", "title": title,
		})
		if response.Code != http.StatusOK {
			t.Fatalf("queue %s status=%d body=%s", title, response.Code, response.Body.String())
		}
		decodeCastTestJSON(t, response.Body, &queue)
	}
	secondID := queue.Items[1].ID
	move := doCastTestRequest(t, handler, http.MethodPost, "/api/cast/queue/move", map[string]any{"id": secondID, "action": "first"})
	if move.Code != http.StatusOK {
		t.Fatalf("move status=%d body=%s", move.Code, move.Body.String())
	}
	decodeCastTestJSON(t, move.Body, &queue)
	if queue.Revision == 0 || queue.LastChange == nil || !queue.LastChange.UndoAvailable || queue.LastChange.Action != "设为下一条" || queue.LastChange.Actor == "" {
		t.Fatalf("move change=%+v revision=%d", queue.LastChange, queue.Revision)
	}
	moveRevision := queue.Revision

	undo := doCastTestRequest(t, handler, http.MethodPost, "/api/cast/queue/undo", map[string]any{"revision": moveRevision})
	if undo.Code != http.StatusOK {
		t.Fatalf("undo status=%d body=%s", undo.Code, undo.Body.String())
	}
	decodeCastTestJSON(t, undo.Body, &queue)
	if got := []string{queue.Items[0].Title, queue.Items[1].Title}; !slices.Equal(got, []string{"First", "Second"}) {
		t.Fatalf("undo order=%v", got)
	}
	if queue.Revision <= moveRevision || queue.LastChange == nil || queue.LastChange.Action != "撤销上一步" || queue.LastChange.UndoAvailable {
		t.Fatalf("undo change=%+v revision=%d", queue.LastChange, queue.Revision)
	}

	repeat := doCastTestRequest(t, handler, http.MethodPost, "/api/cast/queue/undo", map[string]any{"revision": moveRevision})
	if repeat.Code != http.StatusConflict {
		t.Fatalf("repeat undo status=%d body=%s", repeat.Code, repeat.Body.String())
	}
}

func TestCastQueueUndoRejectsStaleAndPlaybackMutations(t *testing.T) {
	t.Parallel()

	application := newCastTestApp(t)
	handler := application.Routes()
	queueItem := func(title string) CastQueueResponse {
		t.Helper()
		response := doCastTestRequest(t, handler, http.MethodPost, "/api/cast/queue", map[string]any{
			"url": "https://example.com/" + strings.ToLower(title) + ".mp4", "title": title,
		})
		if response.Code != http.StatusOK {
			t.Fatalf("queue %s status=%d body=%s", title, response.Code, response.Body.String())
		}
		var queue CastQueueResponse
		decodeCastTestJSON(t, response.Body, &queue)
		return queue
	}
	first := queueItem("First")
	second := queueItem("Second")
	stale := doCastTestRequest(t, handler, http.MethodPost, "/api/cast/queue/undo", map[string]any{"revision": first.Revision})
	if stale.Code != http.StatusConflict {
		t.Fatalf("stale undo status=%d body=%s", stale.Code, stale.Body.String())
	}

	play := doCastTestRequest(t, handler, http.MethodPost, "/api/cast/queue/play", map[string]any{"id": second.Items[0].ID})
	if play.Code != http.StatusOK {
		t.Fatalf("play status=%d body=%s", play.Code, play.Body.String())
	}
	var played CastQueuePlayResponse
	decodeCastTestJSON(t, play.Body, &played)
	if played.Queue.LastChange == nil || played.Queue.LastChange.Action != "开始播放" || played.Queue.LastChange.UndoAvailable {
		t.Fatalf("play change=%+v", played.Queue.LastChange)
	}
	undoAfterPlay := doCastTestRequest(t, handler, http.MethodPost, "/api/cast/queue/undo", map[string]any{"revision": second.Revision})
	if undoAfterPlay.Code != http.StatusConflict {
		t.Fatalf("undo after play status=%d body=%s", undoAfterPlay.Code, undoAfterPlay.Body.String())
	}
}

func TestCastQueueAutomaticNextInvalidatesUndo(t *testing.T) {
	t.Parallel()

	application := newCastTestApp(t)
	handler := application.Routes()
	start := doCastTestRequest(t, handler, http.MethodPost, "/api/cast/start", map[string]any{
		"url": "https://example.com/current.mp4", "title": "Current",
	})
	if start.Code != http.StatusOK {
		t.Fatalf("start status=%d body=%s", start.Code, start.Body.String())
	}
	var status CastStatus
	decodeCastTestJSON(t, start.Body, &status)
	queued := doCastTestRequest(t, handler, http.MethodPost, "/api/cast/queue", map[string]any{
		"url": "https://example.com/next.mp4", "title": "Next", "queuePosition": "next",
	})
	if queued.Code != http.StatusOK {
		t.Fatalf("queue status=%d body=%s", queued.Code, queued.Body.String())
	}
	var before CastQueueResponse
	decodeCastTestJSON(t, queued.Body, &before)
	ended := doCastTestRequest(t, handler, http.MethodPost, "/api/cast/receiver", map[string]any{"id": status.ID, "status": "ended"})
	if ended.Code != http.StatusOK {
		t.Fatalf("ended status=%d body=%s", ended.Code, ended.Body.String())
	}
	after := application.currentCastQueue()
	if after.LastChange == nil || after.LastChange.Action != "自动播放下一条" || after.LastChange.UndoAvailable || len(after.Items) != 0 {
		t.Fatalf("automatic next queue=%+v", after)
	}
	undo := doCastTestRequest(t, handler, http.MethodPost, "/api/cast/queue/undo", map[string]any{"revision": before.Revision})
	if undo.Code != http.StatusConflict {
		t.Fatalf("undo automatic next status=%d body=%s", undo.Code, undo.Body.String())
	}
}

func TestCastQueueReorderRejectsInvalidIDs(t *testing.T) {
	t.Parallel()

	application := newCastTestApp(t)
	handler := application.Routes()

	response := doCastTestRequest(t, handler, http.MethodPost, "/api/cast/queue", map[string]any{
		"url":   "https://example.com/first.mp4",
		"title": "First",
	})
	if response.Code != http.StatusOK {
		t.Fatalf("queue status=%d body=%s", response.Code, response.Body.String())
	}
	var queue CastQueueResponse
	decodeCastTestJSON(t, response.Body, &queue)
	if len(queue.Items) != 1 {
		t.Fatalf("unexpected queue: %+v", queue)
	}

	for name, ids := range map[string][]string{
		"missing":    {"missing-item"},
		"incomplete": {},
		"duplicate":  {queue.Items[0].ID, queue.Items[0].ID},
	} {
		t.Run(name, func(t *testing.T) {
			t.Parallel()
			reorder := doCastTestRequest(t, handler, http.MethodPost, "/api/cast/queue/reorder", map[string]any{"ids": ids})
			if reorder.Code != http.StatusBadRequest {
				t.Fatalf("reorder status=%d body=%s", reorder.Code, reorder.Body.String())
			}
		})
	}
}

func TestCastQueueDisplayCanRetargetQueuedItem(t *testing.T) {
	t.Parallel()

	executor := &recordingExecutor{}
	application := newMacroTestApp(t, executor)
	handler := application.Routes()

	response := doCastTestRequest(t, handler, http.MethodPost, "/api/cast/queue", map[string]any{
		"url":   "https://example.com/first.mp4",
		"title": "First",
	})
	if response.Code != http.StatusOK {
		t.Fatalf("queue status=%d body=%s", response.Code, response.Body.String())
	}
	var queue CastQueueResponse
	decodeCastTestJSON(t, response.Body, &queue)
	if len(queue.Items) != 1 || queue.Items[0].ReceiverDisplayID != "" {
		t.Fatalf("unexpected queue: %+v", queue)
	}

	retarget := doCastTestRequest(t, handler, http.MethodPost, "/api/cast/queue/display", map[string]any{
		"id":                queue.Items[0].ID,
		"receiverDisplayId": "display-1",
	})
	if retarget.Code != http.StatusOK {
		t.Fatalf("retarget status=%d body=%s", retarget.Code, retarget.Body.String())
	}
	decodeCastTestJSON(t, retarget.Body, &queue)
	if len(queue.Items) != 1 || queue.Items[0].ReceiverDisplayID != "display-1" {
		t.Fatalf("queued item display target not updated: %+v", queue)
	}

	next := doCastTestRequest(t, handler, http.MethodPost, "/api/cast/queue/next", nil)
	if next.Code != http.StatusOK {
		t.Fatalf("next status=%d body=%s", next.Code, next.Body.String())
	}
	var played CastQueuePlayResponse
	decodeCastTestJSON(t, next.Body, &played)
	if played.Cast.ReceiverDisplayID != "display-1" || !strings.Contains(played.Cast.ReceiverDisplayName, "E1") {
		t.Fatalf("retargeted queue item did not move receiver to E1: %+v", played.Cast)
	}
	executor.assertCalls(t, []string{"tv:cast-receiver:f11", "system:window_move_display_display-1"})
}

func TestCastQueueDisplayRejectsInvalidTarget(t *testing.T) {
	t.Parallel()

	application := newCastTestApp(t)
	handler := application.Routes()

	response := doCastTestRequest(t, handler, http.MethodPost, "/api/cast/queue", map[string]any{
		"url":   "https://example.com/first.mp4",
		"title": "First",
	})
	if response.Code != http.StatusOK {
		t.Fatalf("queue status=%d body=%s", response.Code, response.Body.String())
	}
	var queue CastQueueResponse
	decodeCastTestJSON(t, response.Body, &queue)

	retarget := doCastTestRequest(t, handler, http.MethodPost, "/api/cast/queue/display", map[string]any{
		"id":                queue.Items[0].ID,
		"receiverDisplayId": "display 2",
	})
	if retarget.Code != http.StatusBadRequest {
		t.Fatalf("retarget invalid target status=%d body=%s", retarget.Code, retarget.Body.String())
	}
}

func TestCastHistoryRecordsRecentItemsAndBootstrap(t *testing.T) {
	t.Parallel()

	application := newCastTestApp(t)
	handler := application.Routes()

	first := doCastTestRequest(t, handler, http.MethodPost, "/api/cast/start", map[string]any{
		"url":    "https://example.com/first.mp4",
		"title":  "First",
		"source": "Phone",
	})
	if first.Code != http.StatusOK {
		t.Fatalf("start first status=%d body=%s", first.Code, first.Body.String())
	}
	second := doCastTestRequest(t, handler, http.MethodPost, "/api/cast/queue", map[string]any{
		"url":    "https://example.com/second.mp4",
		"title":  "Second",
		"source": "Phone",
	})
	if second.Code != http.StatusOK {
		t.Fatalf("queue second status=%d body=%s", second.Code, second.Body.String())
	}
	repeat := doCastTestRequest(t, handler, http.MethodPost, "/api/cast/start", map[string]any{
		"url":    "https://example.com/first.mp4",
		"title":  "First Again",
		"source": "Phone",
	})
	if repeat.Code != http.StatusOK {
		t.Fatalf("repeat first status=%d body=%s", repeat.Code, repeat.Body.String())
	}

	history := application.store.CastHistory()
	if len(history) != 2 {
		t.Fatalf("unexpected history length: %+v", history)
	}
	if history[0].URL != "https://example.com/first.mp4" || history[0].Title != "First Again" || history[0].Count != 2 {
		t.Fatalf("first URL should be deduplicated and moved to top: %+v", history)
	}
	if history[1].URL != "https://example.com/second.mp4" || history[1].Count != 1 {
		t.Fatalf("second URL should remain in history: %+v", history)
	}

	bootstrap := doCastTestRequest(t, handler, http.MethodGet, "/api/bootstrap", nil)
	if bootstrap.Code != http.StatusOK {
		t.Fatalf("bootstrap status=%d body=%s", bootstrap.Code, bootstrap.Body.String())
	}
	var payload bootstrapResponse
	decodeCastTestJSON(t, bootstrap.Body, &payload)
	if len(payload.CastHistory) != 2 || payload.CastHistory[0].URL != "https://example.com/first.mp4" {
		t.Fatalf("bootstrap missing cast history: %+v", payload.CastHistory)
	}

	retarget := doCastTestRequest(t, handler, http.MethodPost, "/api/cast/history/display", map[string]any{
		"id":                history[0].ID,
		"receiverDisplayId": "display-2",
	})
	if retarget.Code != http.StatusOK {
		t.Fatalf("retarget history status=%d body=%s", retarget.Code, retarget.Body.String())
	}
	history = nil
	decodeCastTestJSON(t, retarget.Body, &history)
	if len(history) != 2 || history[0].ReceiverDisplayID != "display-2" {
		t.Fatalf("history display target not updated: %+v", history)
	}

	clearTarget := doCastTestRequest(t, handler, http.MethodPost, "/api/cast/history/display", map[string]any{
		"id":                history[0].ID,
		"receiverDisplayId": "",
	})
	if clearTarget.Code != http.StatusOK {
		t.Fatalf("clear history target status=%d body=%s", clearTarget.Code, clearTarget.Body.String())
	}
	history = nil
	decodeCastTestJSON(t, clearTarget.Body, &history)
	if len(history) != 2 || history[0].ReceiverDisplayID != "" {
		t.Fatalf("history display target not cleared: %+v", history)
	}
}

func TestCastQueuePlaybackModesAdvanceAndPersist(t *testing.T) {
	statePath := filepath.Join(t.TempDir(), "state.json")
	stateStore, err := store.New(statePath)
	if err != nil {
		t.Fatal(err)
	}
	application, err := New(Options{
		DisableNetworkServices: true,
		Addr:                   "127.0.0.1:4545", DeviceName: "CAATV Modes", Store: stateStore,
		Executor: control.NewNoopExecutor(log.New(io.Discard, "", 0)), Logger: log.New(io.Discard, "", 0), Assets: ui.Files,
	})
	if err != nil {
		t.Fatal(err)
	}
	handler := application.Routes()

	start := doCastTestRequest(t, handler, http.MethodPost, "/api/cast/start", map[string]any{
		"url": "https://example.com/episode-a.mp4", "title": "Episode A", "mode": "media",
	})
	var current CastStatus
	decodeCastTestJSON(t, start.Body, &current)
	for _, item := range []map[string]any{
		{"url": "https://example.com/episode-b.mp4", "title": "Episode B", "mode": "media"},
		{"url": "https://example.com/episode-c.mp4", "title": "Episode C", "mode": "media"},
	} {
		if queued := doCastTestRequest(t, handler, http.MethodPost, "/api/cast/queue", item); queued.Code != http.StatusOK {
			t.Fatalf("queue status=%d body=%s", queued.Code, queued.Body.String())
		}
	}
	mode := doCastTestRequest(t, handler, http.MethodPost, "/api/cast/queue/playback-mode", map[string]any{"mode": "repeat_all"})
	var queue CastQueueResponse
	decodeCastTestJSON(t, mode.Body, &queue)
	if mode.Code != http.StatusOK || queue.PlaybackMode != "repeat_all" || queue.PlaybackModeLabel != "列表循环" {
		t.Fatalf("mode status=%d queue=%+v", mode.Code, queue)
	}
	ended := doCastTestRequest(t, handler, http.MethodPost, "/api/cast/receiver", map[string]any{"id": current.ID, "status": "ended"})
	decodeCastTestJSON(t, ended.Body, &current)
	queue = application.currentCastQueue()
	if current.Title != "Episode B" || len(queue.Items) != 2 || queue.Items[0].Title != "Episode C" || queue.Items[1].Title != "Episode A" {
		t.Fatalf("repeat-all advance cast=%+v queue=%+v", current, queue)
	}

	next := doCastTestRequest(t, handler, http.MethodPost, "/api/cast/queue/next", nil)
	var played CastQueuePlayResponse
	decodeCastTestJSON(t, next.Body, &played)
	if next.Code != http.StatusOK || played.Cast.Title != "Episode C" || len(played.Queue.Items) != 2 || played.Queue.Items[1].Title != "Episode B" {
		t.Fatalf("repeat-all manual next status=%d response=%+v", next.Code, played)
	}

	application.Close()
	reloaded, err := store.New(statePath)
	if err != nil {
		t.Fatal(err)
	}
	if got := reloaded.CastQueuePlaybackMode(); got != "repeat_all" {
		t.Fatalf("persisted mode=%q", got)
	}
}

func TestCastQueuePersistsAndRestoresAcrossAppRestart(t *testing.T) {
	statePath := filepath.Join(t.TempDir(), "state.json")
	openApp := func(deviceName string) *App {
		t.Helper()
		stateStore, err := store.New(statePath)
		if err != nil {
			t.Fatalf("store: %v", err)
		}
		application, err := New(Options{
			DisableNetworkServices: true,
			Addr:                   "127.0.0.1:4545", DeviceName: deviceName, Store: stateStore,
			Executor: control.NewNoopExecutor(log.New(io.Discard, "", 0)), Logger: log.New(io.Discard, "", 0), Assets: ui.Files,
		})
		if err != nil {
			t.Fatalf("app: %v", err)
		}
		return application
	}

	first := openApp("CAATV Queue Save")
	for _, item := range []map[string]any{
		{"url": "https://example.com/episode-a.mp4", "title": "Episode A", "source": "手机 A", "mode": "media", "startTime": 12},
		{"url": "https://example.com/episode-b.mp4", "title": "Episode B", "source": "手机 B", "mode": "media", "startTime": 34},
		{"url": "https://example.com/episode-c.mp4", "title": "Episode C", "source": "手机 C", "mode": "media", "startTime": 56},
	} {
		response := doCastTestRequest(t, first.Routes(), http.MethodPost, "/api/cast/queue", item)
		if response.Code != http.StatusOK {
			first.Close()
			t.Fatalf("queue status=%d body=%s", response.Code, response.Body.String())
		}
	}
	shuffled := doCastTestRequest(t, first.Routes(), http.MethodPost, "/api/cast/queue/shuffle", nil)
	var before CastQueueResponse
	decodeCastTestJSON(t, shuffled.Body, &before)
	if shuffled.Code != http.StatusOK || !before.Persisted || len(before.Items) != 3 {
		first.Close()
		t.Fatalf("shuffle status=%d queue=%+v", shuffled.Code, before)
	}
	first.Close()

	second := openApp("CAATV Queue Restore")
	restored := second.currentCastQueue()
	if !restored.Persisted || restored.Revision != 1 || len(restored.Items) != len(before.Items) {
		second.Close()
		t.Fatalf("unexpected restored queue: %+v", restored)
	}
	for index := range before.Items {
		if restored.Items[index].ID != before.Items[index].ID || restored.Items[index].URL != before.Items[index].URL || restored.Items[index].Title != before.Items[index].Title || restored.Items[index].StartTime != before.Items[index].StartTime {
			second.Close()
			t.Fatalf("restored item %d mismatch: before=%+v after=%+v", index, before.Items[index], restored.Items[index])
		}
	}
	if restored.LastChange == nil || restored.LastChange.Actor != "电脑" || restored.LastChange.Action != "恢复待播" || restored.LastChange.ItemTitle != "3 条内容" || restored.LastChange.UndoAvailable {
		second.Close()
		t.Fatalf("unexpected restore explanation: %+v", restored)
	}
	cleared := doCastTestRequest(t, second.Routes(), http.MethodPost, "/api/cast/queue/clear", nil)
	if cleared.Code != http.StatusOK {
		second.Close()
		t.Fatalf("clear status=%d body=%s", cleared.Code, cleared.Body.String())
	}
	second.Close()

	third := openApp("CAATV Queue Cleared")
	defer third.Close()
	if queue := third.currentCastQueue(); len(queue.Items) != 0 || !queue.Persisted || queue.LastChange != nil {
		t.Fatalf("cleared queue returned after restart: %+v", queue)
	}
}

func TestCastQueueRestoreDropsMissingLocalMediaAndPersistsCleanup(t *testing.T) {
	statePath := filepath.Join(t.TempDir(), "state.json")
	stateStore, err := store.New(statePath)
	if err != nil {
		t.Fatal(err)
	}
	now := time.Now()
	if err := stateStore.SetCastQueue([]store.CastQueueItem{
		{ID: "missing-local", URL: "http://127.0.0.1:4545/api/files/media?id=missing", Title: "Missing Local", AddedAt: now},
		{ID: "remote", URL: "https://example.com/remote.mp4", Title: "Remote", AddedBy: "手机", Mode: "media", AddedAt: now.Add(time.Second)},
	}); err != nil {
		t.Fatal(err)
	}
	application, err := New(Options{
		DisableNetworkServices: true,
		Addr:                   "127.0.0.1:4545", DeviceName: "CAATV Queue Cleanup", Store: stateStore,
		Executor: control.NewNoopExecutor(log.New(io.Discard, "", 0)), Logger: log.New(io.Discard, "", 0), Assets: ui.Files,
	})
	if err != nil {
		t.Fatal(err)
	}
	defer application.Close()

	restored := application.currentCastQueue()
	if !restored.Persisted || len(restored.Items) != 1 || restored.Items[0].ID != "remote" || restored.LastChange == nil || restored.LastChange.ItemTitle != "1 条内容" {
		t.Fatalf("missing local item was not cleaned: %+v", restored)
	}
	persisted := stateStore.CastQueue()
	if len(persisted) != 1 || persisted[0].ID != "remote" {
		t.Fatalf("cleaned queue was not written back: %+v", persisted)
	}
}

func TestCastQueueRepeatOneRestartsMediaWithoutConsumingQueue(t *testing.T) {
	application := newCastTestApp(t)
	handler := application.Routes()
	start := doCastTestRequest(t, handler, http.MethodPost, "/api/cast/start", map[string]any{
		"url": "https://example.com/repeat.mp4", "title": "Repeat", "mode": "media",
	})
	var before CastStatus
	decodeCastTestJSON(t, start.Body, &before)
	doCastTestRequest(t, handler, http.MethodPost, "/api/cast/queue", map[string]any{
		"url": "https://example.com/next.mp4", "title": "Next", "mode": "media",
	})
	doCastTestRequest(t, handler, http.MethodPost, "/api/cast/queue/playback-mode", map[string]any{"mode": "repeat_one"})
	queueBefore := application.currentCastQueue()
	ended := doCastTestRequest(t, handler, http.MethodPost, "/api/cast/receiver", map[string]any{
		"id": before.ID, "status": "ended", "positionSeconds": 90, "durationSeconds": 90,
	})
	var after CastStatus
	decodeCastTestJSON(t, ended.Body, &after)
	queueAfter := application.currentCastQueue()
	if ended.Code != http.StatusOK || !after.Active || after.ID == before.ID || after.URL != before.URL || after.PositionSeconds != 0 {
		t.Fatalf("repeat-one status=%d before=%+v after=%+v", ended.Code, before, after)
	}
	if queueAfter.Revision != queueBefore.Revision || len(queueAfter.Items) != 1 || queueAfter.Items[0].Title != "Next" {
		t.Fatalf("repeat-one consumed queue: before=%+v after=%+v", queueBefore, queueAfter)
	}
}

func TestCastQueueRepeatOneRestartsBrowserPageInPlace(t *testing.T) {
	application := newCastTestApp(t)
	handler := application.Routes()
	pageURL := "https://www.bilibili.com/video/BVrepeat"
	start := doCastTestRequest(t, handler, http.MethodPost, "/api/cast/start", map[string]any{
		"url": pageURL, "title": "Bilibili Repeat", "mode": "page",
	})
	var before CastStatus
	decodeCastTestJSON(t, start.Body, &before)
	doCastTestRequest(t, handler, http.MethodPost, "/api/cast/queue/playback-mode", map[string]any{"mode": "repeat_one"})
	ended := doCastTestRequest(t, handler, http.MethodPost, "/api/cast/browser-source", map[string]any{
		"url": pageURL, "pageId": "repeat-page", "title": "Bilibili Repeat",
		"player": map[string]any{"present": true, "status": "ended", "positionSeconds": 120, "durationSeconds": 120},
	})
	if ended.Code != http.StatusOK {
		t.Fatalf("browser ended status=%d body=%s", ended.Code, ended.Body.String())
	}
	after := application.currentCastStatus()
	command := application.currentBrowserCommandSince("0")
	if after.ID != before.ID || !after.Active || after.Command != "restart" || after.Status != "loading" || command == nil || command.Action != "restart" {
		t.Fatalf("browser repeat after=%+v command=%+v", after, command)
	}
	seq := command.Seq
	doCastTestRequest(t, handler, http.MethodPost, "/api/cast/browser-source", map[string]any{
		"url": pageURL, "pageId": "repeat-page", "title": "Bilibili Repeat",
		"player": map[string]any{"present": true, "status": "ended", "positionSeconds": 120, "durationSeconds": 120},
	})
	if duplicate := application.currentBrowserCommandSince("0"); duplicate == nil || duplicate.Seq != seq {
		t.Fatalf("duplicate ended queued another restart: before=%d after=%+v", seq, duplicate)
	}
}

func TestCastQueuePlaybackModeRejectsInvalidValueAndKeepsUndo(t *testing.T) {
	application := newCastTestApp(t)
	handler := application.Routes()
	queued := doCastTestRequest(t, handler, http.MethodPost, "/api/cast/queue", map[string]any{
		"url": "https://example.com/undo.mp4", "title": "Undo", "mode": "media",
	})
	var queue CastQueueResponse
	decodeCastTestJSON(t, queued.Body, &queue)
	removed := doCastTestRequest(t, handler, http.MethodPost, "/api/cast/queue/remove", map[string]any{"id": queue.Items[0].ID})
	decodeCastTestJSON(t, removed.Body, &queue)
	if invalid := doCastTestRequest(t, handler, http.MethodPost, "/api/cast/queue/playback-mode", map[string]any{"mode": "shuffle"}); invalid.Code != http.StatusBadRequest {
		t.Fatalf("invalid mode status=%d body=%s", invalid.Code, invalid.Body.String())
	}
	if valid := doCastTestRequest(t, handler, http.MethodPost, "/api/cast/queue/playback-mode", map[string]any{"mode": "repeat_one"}); valid.Code != http.StatusOK {
		t.Fatalf("valid mode status=%d body=%s", valid.Code, valid.Body.String())
	}
	undo := doCastTestRequest(t, handler, http.MethodPost, "/api/cast/queue/undo", map[string]any{"revision": queue.Revision})
	decodeCastTestJSON(t, undo.Body, &queue)
	if undo.Code != http.StatusOK || len(queue.Items) != 1 || queue.PlaybackMode != "repeat_one" {
		t.Fatalf("mode invalidated queue undo status=%d queue=%+v", undo.Code, queue)
	}
}

func TestCastHistoryRemoveAndClear(t *testing.T) {
	t.Parallel()

	application := newCastTestApp(t)
	handler := application.Routes()

	for _, item := range []struct {
		url   string
		title string
	}{
		{url: "https://example.com/first.mp4", title: "First"},
		{url: "https://example.com/second.mp4", title: "Second"},
	} {
		response := doCastTestRequest(t, handler, http.MethodPost, "/api/cast/start", map[string]any{
			"url":   item.url,
			"title": item.title,
		})
		if response.Code != http.StatusOK {
			t.Fatalf("start %s status=%d body=%s", item.title, response.Code, response.Body.String())
		}
	}
	history := application.store.CastHistory()
	if len(history) != 2 {
		t.Fatalf("unexpected history before remove: %+v", history)
	}

	remove := doCastTestRequest(t, handler, http.MethodPost, "/api/cast/history/remove", map[string]any{
		"url": "https://example.com/first.mp4",
	})
	if remove.Code != http.StatusOK {
		t.Fatalf("remove status=%d body=%s", remove.Code, remove.Body.String())
	}
	decodeCastTestJSON(t, remove.Body, &history)
	if len(history) != 1 || history[0].URL != "https://example.com/second.mp4" {
		t.Fatalf("unexpected history after remove: %+v", history)
	}

	clear := doCastTestRequest(t, handler, http.MethodPost, "/api/cast/history/clear", nil)
	if clear.Code != http.StatusOK {
		t.Fatalf("clear status=%d body=%s", clear.Code, clear.Body.String())
	}
	decodeCastTestJSON(t, clear.Body, &history)
	if len(history) != 0 {
		t.Fatalf("history should be empty after clear: %+v", history)
	}
	if current := application.store.CastHistory(); len(current) != 0 {
		t.Fatalf("stored history should be empty after clear: %+v", current)
	}
}

func TestCastFavoritesSaveRemoveClearAndBootstrap(t *testing.T) {
	t.Parallel()

	application := newCastTestApp(t)
	handler := application.Routes()

	save := doCastTestRequest(t, handler, http.MethodPost, "/api/cast/favorites/save", map[string]any{
		"url":               "https://example.com/favorite.mp4",
		"title":             "Favorite",
		"source":            "Phone",
		"receiverDisplayId": "display-1",
	})
	if save.Code != http.StatusOK {
		t.Fatalf("save favorite status=%d body=%s", save.Code, save.Body.String())
	}
	var favorites []store.CastFavoriteItem
	decodeCastTestJSON(t, save.Body, &favorites)
	if len(favorites) != 1 || favorites[0].URL != "https://example.com/favorite.mp4" || favorites[0].ReceiverDisplayID != "display-1" {
		t.Fatalf("unexpected favorites after save: %+v", favorites)
	}

	bootstrap := doCastTestRequest(t, handler, http.MethodGet, "/api/bootstrap", nil)
	if bootstrap.Code != http.StatusOK {
		t.Fatalf("bootstrap status=%d body=%s", bootstrap.Code, bootstrap.Body.String())
	}
	var payload bootstrapResponse
	decodeCastTestJSON(t, bootstrap.Body, &payload)
	if len(payload.CastFavorites) != 1 || payload.CastFavorites[0].URL != "https://example.com/favorite.mp4" {
		t.Fatalf("bootstrap missing cast favorites: %+v", payload.CastFavorites)
	}

	start := doCastTestRequest(t, handler, http.MethodPost, "/api/cast/start", map[string]any{
		"url":   "https://example.com/favorite.mp4",
		"title": "Favorite",
	})
	if start.Code != http.StatusOK {
		t.Fatalf("start favorite status=%d body=%s", start.Code, start.Body.String())
	}
	favorites = application.store.CastFavorites()
	if len(favorites) != 1 || favorites[0].LastUsedAt.IsZero() {
		t.Fatalf("favorite should record last used time after cast start: %+v", favorites)
	}

	retarget := doCastTestRequest(t, handler, http.MethodPost, "/api/cast/favorites/display", map[string]any{
		"id":                favorites[0].ID,
		"receiverDisplayId": "display-2",
	})
	if retarget.Code != http.StatusOK {
		t.Fatalf("retarget favorite status=%d body=%s", retarget.Code, retarget.Body.String())
	}
	decodeCastTestJSON(t, retarget.Body, &favorites)
	if len(favorites) != 1 || favorites[0].ReceiverDisplayID != "display-2" {
		t.Fatalf("favorite display target not updated: %+v", favorites)
	}

	clearTarget := doCastTestRequest(t, handler, http.MethodPost, "/api/cast/favorites/display", map[string]any{
		"id":                favorites[0].ID,
		"receiverDisplayId": "",
	})
	if clearTarget.Code != http.StatusOK {
		t.Fatalf("clear favorite target status=%d body=%s", clearTarget.Code, clearTarget.Body.String())
	}
	favorites = nil
	decodeCastTestJSON(t, clearTarget.Body, &favorites)
	if len(favorites) != 1 || favorites[0].ReceiverDisplayID != "" {
		t.Fatalf("favorite display target not cleared: %+v", favorites)
	}

	remove := doCastTestRequest(t, handler, http.MethodPost, "/api/cast/favorites/remove", map[string]any{
		"url": "https://example.com/favorite.mp4",
	})
	if remove.Code != http.StatusOK {
		t.Fatalf("remove favorite status=%d body=%s", remove.Code, remove.Body.String())
	}
	decodeCastTestJSON(t, remove.Body, &favorites)
	if len(favorites) != 0 {
		t.Fatalf("favorite should be removed: %+v", favorites)
	}

	for _, item := range []struct {
		url   string
		title string
	}{
		{url: "https://example.com/a.mp4", title: "A"},
		{url: "https://example.com/b.mp4", title: "B"},
	} {
		response := doCastTestRequest(t, handler, http.MethodPost, "/api/cast/favorites/save", map[string]any{
			"url":   item.url,
			"title": item.title,
		})
		if response.Code != http.StatusOK {
			t.Fatalf("save %s favorite status=%d body=%s", item.title, response.Code, response.Body.String())
		}
	}
	clear := doCastTestRequest(t, handler, http.MethodPost, "/api/cast/favorites/clear", nil)
	if clear.Code != http.StatusOK {
		t.Fatalf("clear favorite status=%d body=%s", clear.Code, clear.Body.String())
	}
	decodeCastTestJSON(t, clear.Body, &favorites)
	if len(favorites) != 0 {
		t.Fatalf("favorites should be empty after clear: %+v", favorites)
	}
}

func TestCastOpenExternalLaunchesCurrentURL(t *testing.T) {
	t.Parallel()

	executor := &recordingExecutor{}
	application := newMacroTestApp(t, executor)
	handler := application.Routes()

	start := doCastTestRequest(t, handler, http.MethodPost, "/api/cast/start", map[string]any{
		"url":   "https://video.example.com/watch/abc",
		"title": "External Page",
		"mode":  "page",
	})
	if start.Code != http.StatusOK {
		t.Fatalf("start status=%d body=%s", start.Code, start.Body.String())
	}
	open := doCastTestRequest(t, handler, http.MethodPost, "/api/cast/control", map[string]any{
		"action": "open_external",
	})
	if open.Code != http.StatusOK {
		t.Fatalf("open external status=%d body=%s", open.Code, open.Body.String())
	}
	var status CastStatus
	decodeCastTestJSON(t, open.Body, &status)
	if status.Command != "open_external" || status.URL != "https://video.example.com/watch/abc" {
		t.Fatalf("unexpected open external status: %+v", status)
	}
	executor.assertCalls(t, []string{"tv:cast-external:f11", "tv:cast-external:f11"})
}

func TestCastStartLaunchesReceiverWhenNoReceiverPresent(t *testing.T) {
	t.Parallel()

	executor := &recordingExecutor{}
	application := newMacroTestApp(t, executor)
	handler := application.Routes()

	start := doCastTestRequest(t, handler, http.MethodPost, "/api/cast/start", map[string]any{
		"url":   "https://video.example.com/movie.mp4",
		"title": "Receiver Movie",
	})
	if start.Code != http.StatusOK {
		t.Fatalf("start status=%d body=%s", start.Code, start.Body.String())
	}
	executor.assertCalls(t, []string{"tv:cast-receiver:f11"})
}

func TestCastStartDoesNotRelaunchFreshIdleReceiver(t *testing.T) {
	t.Parallel()

	executor := &recordingExecutor{}
	application := newMacroTestApp(t, executor)
	handler := application.Routes()

	idle := doCastTestRequest(t, handler, http.MethodPost, "/api/cast/receiver", map[string]any{
		"status": "idle",
	})
	if idle.Code != http.StatusOK {
		t.Fatalf("idle receiver status=%d body=%s", idle.Code, idle.Body.String())
	}
	start := doCastTestRequest(t, handler, http.MethodPost, "/api/cast/start", map[string]any{
		"url":   "https://video.example.com/movie.mp4",
		"title": "Receiver Movie",
	})
	if start.Code != http.StatusOK {
		t.Fatalf("start status=%d body=%s", start.Code, start.Body.String())
	}
	executor.assertCalls(t, nil)
}

func TestCastBrowserSourceReportAppearsInBootstrap(t *testing.T) {
	t.Parallel()

	application := newCastTestApp(t)
	handler := application.Routes()
	report := doCastTestRequest(t, handler, http.MethodPost, "/api/cast/browser-source", map[string]any{
		"url":    "https://www.bilibili.com/video/BV1xx411c7mD",
		"pageId": "page-bilibili-1",
		"title":  "Bilibili Video",
		"source": "CAATV Bookmarklet",
		"player": map[string]any{
			"present":           true,
			"status":            "playing",
			"positionSeconds":   95.5,
			"durationSeconds":   3600,
			"muted":             true,
			"volume":            2,
			"playbackRate":      1.25,
			"captionsAvailable": true,
			"captionsEnabled":   true,
			"qualityAvailable":  true,
			"qualityLabel":      "1080P 高清",
			"poster":            "/poster.jpg",
			"element":           "video",
		},
		"candidates": []map[string]any{
			{"url": "/video.mp4", "title": "Relative Media", "type": "video", "contentType": "video/mp4"},
			{"url": "blob:https://www.bilibili.com/opaque", "title": "Blob"},
			{"url": "https://cdn.example.com/master.m3u8", "title": "HLS"},
		},
	})
	if report.Code != http.StatusOK {
		t.Fatalf("report status=%d body=%s", report.Code, report.Body.String())
	}
	if origin := report.Header().Get("Access-Control-Allow-Origin"); origin != "*" {
		t.Fatalf("expected CORS header, got %q", origin)
	}

	bootstrap := doCastTestRequest(t, handler, http.MethodGet, "/api/bootstrap", nil)
	if bootstrap.Code != http.StatusOK {
		t.Fatalf("bootstrap status=%d body=%s", bootstrap.Code, bootstrap.Body.String())
	}
	var info bootstrapResponse
	decodeCastTestJSON(t, bootstrap.Body, &info)
	if info.BrowserSource == nil || info.BrowserSource.PageID != "page-bilibili-1" || info.BrowserSource.Title != "Bilibili Video" || info.BrowserSource.Source != "CAATV Bookmarklet" {
		t.Fatalf("missing browser source in bootstrap: %+v", info.BrowserSource)
	}
	if info.BrowserSource.Player == nil || info.BrowserSource.Player.Status != "playing" || info.BrowserSource.Player.PositionSeconds != 95.5 {
		t.Fatalf("missing browser player state: %+v", info.BrowserSource.Player)
	}
	if len(info.BrowserSources) != 1 || info.BrowserSources[0].PageID != "page-bilibili-1" {
		t.Fatalf("browser source list missing report: %+v", info.BrowserSources)
	}
	if info.BrowserSource.Player.Poster != "https://www.bilibili.com/poster.jpg" || info.BrowserSource.Player.Volume != 1 || info.BrowserSource.Player.PlaybackRate != 1.25 || !info.BrowserSource.Player.Muted {
		t.Fatalf("browser player state not sanitized: %+v", info.BrowserSource.Player)
	}
	if !info.BrowserSource.Player.CaptionsAvailable || !info.BrowserSource.Player.CaptionsEnabled || !info.BrowserSource.Player.QualityAvailable || info.BrowserSource.Player.QualityLabel != "1080P 高清" {
		t.Fatalf("browser player capabilities not sanitized: %+v", info.BrowserSource.Player)
	}
	if len(info.BrowserSource.Candidates) != 2 {
		t.Fatalf("unexpected browser source candidates: %+v", info.BrowserSource.Candidates)
	}
	if info.BrowserSource.Candidates[0].URL != "https://www.bilibili.com/video.mp4" || info.BrowserSource.Candidates[0].Mode != "media" {
		t.Fatalf("relative media candidate not normalized: %+v", info.BrowserSource.Candidates[0])
	}
}

func TestBrowserSourcesExposeAndTargetMultiplePages(t *testing.T) {
	application := newMacroTestApp(t, &recordingExecutor{})
	handler := application.Routes()
	for _, source := range []map[string]any{
		{"url": "https://www.bilibili.com/video/one", "pageId": "page-one", "title": "Video One", "player": map[string]any{"present": true, "status": "paused", "element": "video"}},
		{"url": "https://www.youtube.com/watch?v=two", "pageId": "page-two", "title": "Video Two", "player": map[string]any{"present": true, "status": "playing", "element": "video"}},
	} {
		report := doCastTestRequest(t, handler, http.MethodPost, "/api/cast/browser-source", source)
		if report.Code != http.StatusOK {
			t.Fatalf("browser source report status=%d body=%s", report.Code, report.Body.String())
		}
	}

	host := doCastTestRequest(t, handler, http.MethodGet, "/api/host", nil)
	if host.Code != http.StatusOK {
		t.Fatalf("host status=%d body=%s", host.Code, host.Body.String())
	}
	var info hostResponse
	decodeCastTestJSON(t, host.Body, &info)
	if len(info.BrowserSources) != 2 {
		t.Fatalf("browser source list = %+v", info.BrowserSources)
	}

	err := application.performAction(context.Background(), actionRequest{Type: "video", Action: "video_speed_up", TargetID: "page-one"})
	if err != nil {
		t.Fatalf("target first browser page: %v", err)
	}
	command := application.currentBrowserCommandSince("0")
	if command == nil || command.PageID != "page-one" || command.Action != "speed_up" {
		t.Fatalf("unexpected browser page command: %+v", command)
	}
}

func TestCastBrowserSourceCommandBridge(t *testing.T) {
	t.Parallel()

	executor := &recordingExecutor{}
	application := newMacroTestApp(t, executor)
	handler := application.Routes()
	pageURL := "https://www.bilibili.com/video/BV1xx411c7mD"

	report := doCastTestRequest(t, handler, http.MethodPost, "/api/cast/browser-source", map[string]any{
		"url":    pageURL,
		"pageId": "page-command-target",
		"title":  "Bilibili Video",
		"player": map[string]any{
			"present":         true,
			"status":          "playing",
			"positionSeconds": 30,
			"durationSeconds": 300,
			"element":         "video",
		},
	})
	if report.Code != http.StatusOK {
		t.Fatalf("report status=%d body=%s", report.Code, report.Body.String())
	}
	start := doCastTestRequest(t, handler, http.MethodPost, "/api/cast/start", map[string]any{
		"url":   pageURL,
		"title": "Bilibili Video",
		"mode":  "page",
	})
	if start.Code != http.StatusOK {
		t.Fatalf("start status=%d body=%s", start.Code, start.Body.String())
	}
	control := doCastTestRequest(t, handler, http.MethodPost, "/api/cast/control", map[string]any{
		"action": "seek",
		"value":  88,
	})
	if control.Code != http.StatusOK {
		t.Fatalf("control status=%d body=%s", control.Code, control.Body.String())
	}
	executor.assertCalls(t, []string{"tv:cast-external:f11"})

	poll := doCastTestRequest(t, handler, http.MethodGet, "/api/cast/browser-source?since=0", nil)
	if poll.Code != http.StatusOK {
		t.Fatalf("poll status=%d body=%s", poll.Code, poll.Body.String())
	}
	var payload struct {
		BrowserCommand *BrowserCommand `json:"browserCommand"`
	}
	decodeCastTestJSON(t, poll.Body, &payload)
	if payload.BrowserCommand == nil || payload.BrowserCommand.Action != "seek" || payload.BrowserCommand.Value != 88 || payload.BrowserCommand.PageID != "page-command-target" {
		t.Fatalf("missing browser command: %+v", payload.BrowserCommand)
	}
	seekSeq := payload.BrowserCommand.Seq

	seen := doCastTestRequest(t, handler, http.MethodGet, fmt.Sprintf("/api/cast/browser-source?since=%d", seekSeq), nil)
	if seen.Code != http.StatusOK {
		t.Fatalf("seen status=%d body=%s", seen.Code, seen.Body.String())
	}
	payload.BrowserCommand = nil
	decodeCastTestJSON(t, seen.Body, &payload)
	if payload.BrowserCommand != nil {
		t.Fatalf("command should not repeat after seq acknowledgement: %+v", payload.BrowserCommand)
	}

	episode := doCastTestRequest(t, handler, http.MethodPost, "/api/cast/control", map[string]any{
		"action": "next_episode",
	})
	if episode.Code != http.StatusOK {
		t.Fatalf("episode control status=%d body=%s", episode.Code, episode.Body.String())
	}
	executor.assertCalls(t, []string{"tv:cast-external:f11"})

	episodePoll := doCastTestRequest(t, handler, http.MethodGet, fmt.Sprintf("/api/cast/browser-source?since=%d", seekSeq), nil)
	if episodePoll.Code != http.StatusOK {
		t.Fatalf("episode poll status=%d body=%s", episodePoll.Code, episodePoll.Body.String())
	}
	payload.BrowserCommand = nil
	decodeCastTestJSON(t, episodePoll.Body, &payload)
	if payload.BrowserCommand == nil || payload.BrowserCommand.Action != "next_episode" {
		t.Fatalf("missing episode browser command: %+v", payload.BrowserCommand)
	}
	episodeSeq := payload.BrowserCommand.Seq

	speed := doCastTestRequest(t, handler, http.MethodPost, "/api/cast/control", map[string]any{
		"action": "speed_up",
	})
	if speed.Code != http.StatusOK {
		t.Fatalf("speed control status=%d body=%s", speed.Code, speed.Body.String())
	}
	speedPoll := doCastTestRequest(t, handler, http.MethodGet, fmt.Sprintf("/api/cast/browser-source?since=%d", episodeSeq), nil)
	if speedPoll.Code != http.StatusOK {
		t.Fatalf("speed poll status=%d body=%s", speedPoll.Code, speedPoll.Body.String())
	}
	payload.BrowserCommand = nil
	decodeCastTestJSON(t, speedPoll.Body, &payload)
	if payload.BrowserCommand == nil || payload.BrowserCommand.Action != "speed_up" {
		t.Fatalf("missing speed browser command: %+v", payload.BrowserCommand)
	}
	speedSeq := payload.BrowserCommand.Seq

	quality := doCastTestRequest(t, handler, http.MethodPost, "/api/cast/control", map[string]any{
		"action": "quality_menu",
	})
	if quality.Code != http.StatusOK {
		t.Fatalf("quality control status=%d body=%s", quality.Code, quality.Body.String())
	}
	qualityPoll := doCastTestRequest(t, handler, http.MethodGet, fmt.Sprintf("/api/cast/browser-source?since=%d", speedSeq), nil)
	if qualityPoll.Code != http.StatusOK {
		t.Fatalf("quality poll status=%d body=%s", qualityPoll.Code, qualityPoll.Body.String())
	}
	payload.BrowserCommand = nil
	decodeCastTestJSON(t, qualityPoll.Body, &payload)
	if payload.BrowserCommand == nil || payload.BrowserCommand.Action != "quality_menu" {
		t.Fatalf("missing quality browser command: %+v", payload.BrowserCommand)
	}
	executor.assertCalls(t, []string{"tv:cast-external:f11"})
}

func TestBrowserCommandResultRequiresLatestTargetedCommand(t *testing.T) {
	t.Parallel()

	application := newMacroTestApp(t, &recordingExecutor{})
	handler := application.Routes()
	pageURL := "https://www.bilibili.com/video/BV1-command-result"
	report := func(result map[string]any) *httptest.ResponseRecorder {
		payload := map[string]any{
			"url":    pageURL,
			"pageId": "page-command-result",
			"title":  "Command Result Video",
			"player": map[string]any{
				"present": true, "status": "playing", "positionSeconds": 90, "durationSeconds": 300, "element": "video",
			},
		}
		if result != nil {
			payload["commandResult"] = result
		}
		return doCastTestRequest(t, handler, http.MethodPost, "/api/cast/browser-source", payload)
	}

	if response := report(nil); response.Code != http.StatusOK {
		t.Fatalf("initial source report status=%d body=%s", response.Code, response.Body.String())
	}
	if err := application.performAction(context.Background(), actionRequest{Type: "video", Action: "video_seek", TargetID: "page-command-result", Value: 90}); err != nil {
		t.Fatalf("queue seek command: %v", err)
	}
	seek := application.currentBrowserCommandSince("0")
	if seek == nil || seek.Action != "seek" {
		t.Fatalf("missing seek command: %+v", seek)
	}
	if response := report(map[string]any{"seq": seek.Seq, "action": "seek", "status": "applied", "positionSeconds": 90}); response.Code != http.StatusOK {
		t.Fatalf("command result report status=%d body=%s", response.Code, response.Body.String())
	}
	source := application.currentBrowserSource()
	if source == nil || source.CommandResult == nil || source.CommandResult.Seq != seek.Seq || source.CommandResult.Status != "applied" || source.CommandResult.PositionSeconds != 90 || source.CommandResult.UpdatedAt.IsZero() {
		t.Fatalf("accepted command result missing: %+v", source)
	}
	if response := report(nil); response.Code != http.StatusOK {
		t.Fatalf("periodic source report status=%d body=%s", response.Code, response.Body.String())
	}
	if source = application.currentBrowserSource(); source == nil || source.CommandResult == nil || source.CommandResult.Seq != seek.Seq {
		t.Fatalf("recent command result should survive periodic reports: %+v", source)
	}

	if err := application.performAction(context.Background(), actionRequest{Type: "video", Action: "video_seek_forward", TargetID: "page-command-result"}); err != nil {
		t.Fatalf("queue next command: %v", err)
	}
	forward := application.currentBrowserCommandSince(strconv.Itoa(seek.Seq))
	if forward == nil || forward.Action != "seek_forward" {
		t.Fatalf("missing forward command: %+v", forward)
	}
	if source = application.currentBrowserSource(); source == nil || source.CommandResult != nil {
		t.Fatalf("new command should clear the previous result: %+v", source)
	}
	if response := report(map[string]any{"seq": seek.Seq, "action": "seek", "status": "applied", "positionSeconds": 100}); response.Code != http.StatusOK {
		t.Fatalf("stale result report status=%d body=%s", response.Code, response.Body.String())
	}
	if source = application.currentBrowserSource(); source == nil || source.CommandResult != nil {
		t.Fatalf("stale result must be rejected: %+v", source)
	}
	if response := report(map[string]any{"seq": forward.Seq, "action": "seek_forward", "status": "fallback", "positionSeconds": 90, "message": "已发送网页快捷键"}); response.Code != http.StatusOK {
		t.Fatalf("fallback result report status=%d body=%s", response.Code, response.Body.String())
	}
	if source = application.currentBrowserSource(); source == nil || source.CommandResult == nil || source.CommandResult.Seq != forward.Seq || source.CommandResult.Status != "fallback" || source.CommandResult.Message != "已发送网页快捷键" {
		t.Fatalf("latest fallback result missing: %+v", source)
	}
}

func TestCastQueuePlayNextAndAutoAdvance(t *testing.T) {
	t.Parallel()

	application := newCastTestApp(t)
	handler := application.Routes()

	first := doCastTestRequest(t, handler, http.MethodPost, "/api/cast/queue", map[string]any{
		"url":   "https://example.com/first.mp4",
		"title": "First",
	})
	if first.Code != http.StatusOK {
		t.Fatalf("queue first status=%d body=%s", first.Code, first.Body.String())
	}
	second := doCastTestRequest(t, handler, http.MethodPost, "/api/cast/queue", map[string]any{
		"url":   "https://example.com/second.mp4",
		"title": "Second",
	})
	if second.Code != http.StatusOK {
		t.Fatalf("queue second status=%d body=%s", second.Code, second.Body.String())
	}
	var queue CastQueueResponse
	decodeCastTestJSON(t, second.Body, &queue)
	if len(queue.Items) != 2 || queue.Items[0].Title != "First" || queue.Items[1].Title != "Second" {
		t.Fatalf("unexpected queue: %+v", queue)
	}

	next := doCastTestRequest(t, handler, http.MethodPost, "/api/cast/queue/next", nil)
	if next.Code != http.StatusOK {
		t.Fatalf("next status=%d body=%s", next.Code, next.Body.String())
	}
	var played CastQueuePlayResponse
	decodeCastTestJSON(t, next.Body, &played)
	if !played.Cast.Active || played.Cast.Title != "First" || len(played.Queue.Items) != 1 {
		t.Fatalf("unexpected next response: %+v", played)
	}

	ended := doCastTestRequest(t, handler, http.MethodPost, "/api/cast/receiver", map[string]any{
		"id":     played.Cast.ID,
		"status": "ended",
	})
	if ended.Code != http.StatusOK {
		t.Fatalf("ended status=%d body=%s", ended.Code, ended.Body.String())
	}
	var advanced CastStatus
	decodeCastTestJSON(t, ended.Body, &advanced)
	if !advanced.Active || advanced.Title != "Second" || advanced.ID == played.Cast.ID {
		t.Fatalf("unexpected auto-advanced status: %+v", advanced)
	}
	if remaining := application.currentCastQueue(); len(remaining.Items) != 0 {
		t.Fatalf("queue should be empty after auto advance: %+v", remaining)
	}
}

func TestCastBrowserSourceEndedAutoAdvancesQueue(t *testing.T) {
	t.Parallel()

	application := newCastTestApp(t)
	handler := application.Routes()
	pageURL := "https://www.bilibili.com/video/BV1xx411c7mD"

	start := doCastTestRequest(t, handler, http.MethodPost, "/api/cast/start", map[string]any{
		"url":   pageURL,
		"title": "Page Episode",
		"mode":  "page",
	})
	if start.Code != http.StatusOK {
		t.Fatalf("start status=%d body=%s", start.Code, start.Body.String())
	}
	queue := doCastTestRequest(t, handler, http.MethodPost, "/api/cast/queue", map[string]any{
		"url":   "https://example.com/next.mp4",
		"title": "Next Episode",
		"mode":  "media",
	})
	if queue.Code != http.StatusOK {
		t.Fatalf("queue status=%d body=%s", queue.Code, queue.Body.String())
	}

	report := doCastTestRequest(t, handler, http.MethodPost, "/api/cast/browser-source", map[string]any{
		"url":   pageURL,
		"title": "Page Episode",
		"player": map[string]any{
			"present":         true,
			"status":          "ended",
			"positionSeconds": 300,
			"durationSeconds": 300,
			"playbackRate":    1,
			"element":         "video",
		},
	})
	if report.Code != http.StatusOK {
		t.Fatalf("browser source report status=%d body=%s", report.Code, report.Body.String())
	}
	current := application.currentCastStatus()
	if !current.Active || current.Title != "Next Episode" || current.URL != "https://example.com/next.mp4" || current.Mode != "media" {
		t.Fatalf("browser source ended should auto advance queue: %+v", current)
	}
	if queue := application.currentCastQueue(); len(queue.Items) != 0 {
		t.Fatalf("queue should be empty after browser source auto advance: %+v", queue)
	}
}

func TestCastReceiverEndedWithoutQueueStopsDLNAPlayback(t *testing.T) {
	t.Parallel()

	application := newCastTestApp(t)
	handler := application.Routes()

	start := doCastTestRequest(t, handler, http.MethodPost, "/api/cast/start", map[string]any{
		"url":   "https://example.com/finale.mp4",
		"title": "Finale",
	})
	if start.Code != http.StatusOK {
		t.Fatalf("start status=%d body=%s", start.Code, start.Body.String())
	}
	var status CastStatus
	decodeCastTestJSON(t, start.Body, &status)

	ended := doCastTestRequest(t, handler, http.MethodPost, "/api/cast/receiver", map[string]any{
		"id":     status.ID,
		"status": "ended",
	})
	if ended.Code != http.StatusOK {
		t.Fatalf("ended status=%d body=%s", ended.Code, ended.Body.String())
	}
	var stopped CastStatus
	decodeCastTestJSON(t, ended.Body, &stopped)
	if stopped.Active || stopped.Status != "ended" {
		t.Fatalf("ended receiver update should stop active playback without queue: %+v", stopped)
	}

	transport := doDLNATestRequest(t, handler, "GetTransportInfo", `<u:GetTransportInfo xmlns:u="urn:schemas-upnp-org:service:AVTransport:1"><InstanceID>0</InstanceID></u:GetTransportInfo>`)
	if transport.Code != http.StatusOK || !strings.Contains(transport.Body.String(), "<CurrentTransportState>STOPPED</CurrentTransportState>") {
		t.Fatalf("transport should be stopped status=%d body=%s", transport.Code, transport.Body.String())
	}
	actions := doDLNATestRequest(t, handler, "GetCurrentTransportActions", `<u:GetCurrentTransportActions xmlns:u="urn:schemas-upnp-org:service:AVTransport:1"><InstanceID>0</InstanceID></u:GetCurrentTransportActions>`)
	if actions.Code != http.StatusOK || !strings.Contains(actions.Body.String(), "<Actions>Play</Actions>") {
		t.Fatalf("ended playback should only expose Play action status=%d body=%s", actions.Code, actions.Body.String())
	}
}

func TestCastPlaybackFailureRetriesWithoutPretendingContentEnded(t *testing.T) {
	t.Parallel()

	application := newCastTestApp(t)
	handler := application.Routes()
	start := doCastTestRequest(t, handler, http.MethodPost, "/api/cast/start", map[string]any{
		"url": "https://example.com/flaky.mp4", "title": "Flaky Episode", "mode": "media",
	})
	if start.Code != http.StatusOK {
		t.Fatalf("start status=%d body=%s", start.Code, start.Body.String())
	}
	var initial CastStatus
	decodeCastTestJSON(t, start.Body, &initial)
	queue := doCastTestRequest(t, handler, http.MethodPost, "/api/cast/queue", map[string]any{
		"url": "https://example.com/next.mp4", "title": "Next Episode", "mode": "media",
	})
	if queue.Code != http.StatusOK {
		t.Fatalf("queue status=%d body=%s", queue.Code, queue.Body.String())
	}

	failure := doCastTestRequest(t, handler, http.MethodPost, "/api/cast/receiver", map[string]any{
		"id": initial.ID, "status": "error", "error": "CDN 暂时不可用",
	})
	if failure.Code != http.StatusOK {
		t.Fatalf("failure status=%d body=%s", failure.Code, failure.Body.String())
	}
	var failed CastStatus
	decodeCastTestJSON(t, failure.Body, &failed)
	if !failed.Active || failed.ID != initial.ID || failed.URL != initial.URL || failed.Status != "error" {
		t.Fatalf("failure must keep the current content instead of advancing: %+v", failed)
	}
	if failed.Recovery == nil || failed.Recovery.State != castRecoveryWaitingRetry || failed.Recovery.Attempt != 1 || failed.Recovery.MaxAttempts != castRecoveryMaxAttempts {
		t.Fatalf("missing shared retry plan: %+v", failed.Recovery)
	}
	if remaining := application.currentCastQueue(); len(remaining.Items) != 1 || remaining.Items[0].Title != "Next Episode" {
		t.Fatalf("a playback error must not consume the queue as an ended event: %+v", remaining)
	}

	if !application.executeAutomaticCastRetry(initial.ID, 1) {
		t.Fatal("scheduled retry should still target the failed session")
	}
	retrying := application.currentCastStatus()
	if retrying.ID != initial.ID || retrying.Status != "loading" || retrying.Command != "reload" || retrying.Recovery == nil || retrying.Recovery.State != castRecoveryRetrying {
		t.Fatalf("unexpected retrying status: %+v", retrying)
	}
	recovered := doCastTestRequest(t, handler, http.MethodPost, "/api/cast/receiver", map[string]any{
		"id": initial.ID, "status": "playing", "positionSeconds": 31,
	})
	var restored CastStatus
	decodeCastTestJSON(t, recovered.Body, &restored)
	if recovered.Code != http.StatusOK || restored.Status != "playing" || restored.Error != "" || restored.Recovery == nil || restored.Recovery.State != castRecoveryRecovered {
		t.Fatalf("successful heartbeat should close the retry cycle: status=%d cast=%+v", recovered.Code, restored)
	}
}

func TestCastPlaybackFailureExhaustionSkipsWithoutLoopingFailedItem(t *testing.T) {
	t.Parallel()

	application := newCastTestApp(t)
	handler := application.Routes()
	if _, err := application.setCastQueuePlaybackMode(castQueuePlaybackRepeatAll, "手机"); err != nil {
		t.Fatal(err)
	}
	start := doCastTestRequest(t, handler, http.MethodPost, "/api/cast/start", map[string]any{
		"url": "https://example.com/broken.mp4", "title": "Broken Episode", "mode": "media",
	})
	var failed CastStatus
	decodeCastTestJSON(t, start.Body, &failed)
	queue := doCastTestRequest(t, handler, http.MethodPost, "/api/cast/queue", map[string]any{
		"url": "https://example.com/healthy.mp4", "title": "Healthy Episode", "mode": "media",
	})
	if start.Code != http.StatusOK || queue.Code != http.StatusOK {
		t.Fatalf("setup failed start=%d queue=%d", start.Code, queue.Code)
	}

	reportFailure := func(message string) CastStatus {
		t.Helper()
		response := doCastTestRequest(t, handler, http.MethodPost, "/api/cast/receiver", map[string]any{
			"id": failed.ID, "status": "error", "error": message,
		})
		var status CastStatus
		decodeCastTestJSON(t, response.Body, &status)
		if response.Code != http.StatusOK {
			t.Fatalf("failure status=%d body=%s", response.Code, response.Body.String())
		}
		return status
	}

	first := reportFailure("网络错误 1")
	if first.Recovery == nil || first.Recovery.Attempt != 1 || !application.executeAutomaticCastRetry(failed.ID, 1) {
		t.Fatalf("first retry was not scheduled: %+v", first.Recovery)
	}
	second := reportFailure("网络错误 2")
	if second.Recovery == nil || second.Recovery.Attempt != 2 || !application.executeAutomaticCastRetry(failed.ID, 2) {
		t.Fatalf("second retry was not scheduled: %+v", second.Recovery)
	}
	exhausted := reportFailure("媒体无法解码")
	if exhausted.Recovery == nil || exhausted.Recovery.State != castRecoveryWaitingSkip || !exhausted.Recovery.CanSkip {
		t.Fatalf("exhausted recovery should wait before skipping: %+v", exhausted.Recovery)
	}

	continued, err := application.skipFailedCastForSession(context.Background(), "电脑自动恢复", true, failed.ID)
	if err != nil {
		t.Fatal(err)
	}
	if !continued.Active || continued.Title != "Healthy Episode" || continued.URL != "https://example.com/healthy.mp4" {
		t.Fatalf("automatic skip did not start the healthy item: %+v", continued)
	}
	if continued.Recovery == nil || continued.Recovery.State != castRecoverySkipped || continued.Recovery.FailedTitle != "Broken Episode" {
		t.Fatalf("missing shared skip explanation: %+v", continued.Recovery)
	}
	if remaining := application.currentCastQueue(); len(remaining.Items) != 0 {
		t.Fatalf("repeat-all must not put the failed item back into the queue: %+v", remaining)
	}
}

func TestCastRecoveryCanBeCancelledAndRetriedByAnotherController(t *testing.T) {
	t.Parallel()

	application := newCastTestApp(t)
	handler := application.Routes()
	start := doCastTestRequest(t, handler, http.MethodPost, "/api/cast/start", map[string]any{
		"url": "https://example.com/manual-retry.mp4", "title": "Manual Retry", "mode": "media",
	})
	var initial CastStatus
	decodeCastTestJSON(t, start.Body, &initial)
	doCastTestRequest(t, handler, http.MethodPost, "/api/cast/receiver", map[string]any{
		"id": initial.ID, "status": "error", "error": "连接被重置",
	})

	cancel := doCastTestRequest(t, handler, http.MethodPost, "/api/cast/control", map[string]any{"action": "cancel_recovery"})
	var cancelled CastStatus
	decodeCastTestJSON(t, cancel.Body, &cancelled)
	if cancel.Code != http.StatusOK || cancelled.Recovery == nil || cancelled.Recovery.State != castRecoveryCancelled || cancelled.Recovery.CanCancel {
		t.Fatalf("cancel status=%d cast=%+v", cancel.Code, cancelled)
	}

	retry := doCastTestRequest(t, handler, http.MethodPost, "/api/cast/control", map[string]any{"action": "retry_failed"})
	var retried CastStatus
	decodeCastTestJSON(t, retry.Body, &retried)
	if retry.Code != http.StatusOK || retried.ID != initial.ID || retried.Command != "reload" || retried.Recovery == nil || retried.Recovery.State != castRecoveryRetrying || retried.Recovery.Actor != "桌面端" {
		t.Fatalf("manual retry status=%d cast=%+v", retry.Code, retried)
	}
}

func TestCompletedRecoveryNoticeCannotControlHealthyCurrentContent(t *testing.T) {
	t.Parallel()

	application := newCastTestApp(t)
	handler := application.Routes()
	start := doCastTestRequest(t, handler, http.MethodPost, "/api/cast/start", map[string]any{
		"url": "https://example.com/broken-notice.mp4", "title": "Broken Notice", "mode": "media",
	})
	var initial CastStatus
	decodeCastTestJSON(t, start.Body, &initial)
	for _, item := range []map[string]any{
		{"url": "https://example.com/healthy-one.mp4", "title": "Healthy One", "mode": "media"},
		{"url": "https://example.com/healthy-two.mp4", "title": "Healthy Two", "mode": "media"},
	} {
		queued := doCastTestRequest(t, handler, http.MethodPost, "/api/cast/queue", item)
		if queued.Code != http.StatusOK {
			t.Fatalf("queue status=%d body=%s", queued.Code, queued.Body.String())
		}
	}
	doCastTestRequest(t, handler, http.MethodPost, "/api/cast/receiver", map[string]any{
		"id": initial.ID, "status": "error", "error": "permanent failure",
	})
	doCastTestRequest(t, handler, http.MethodPost, "/api/cast/control", map[string]any{"action": "cancel_recovery"})
	skipped := doCastTestRequest(t, handler, http.MethodPost, "/api/cast/control", map[string]any{"action": "skip_failed"})
	var healthy CastStatus
	decodeCastTestJSON(t, skipped.Body, &healthy)
	if skipped.Code != http.StatusOK || healthy.Title != "Healthy One" || healthy.Recovery == nil || healthy.Recovery.State != castRecoverySkipped {
		t.Fatalf("skip setup status=%d cast=%+v", skipped.Code, healthy)
	}

	for _, action := range []string{"retry_failed", "skip_failed"} {
		response := doCastTestRequest(t, handler, http.MethodPost, "/api/cast/control", map[string]any{"action": action})
		if response.Code != http.StatusBadRequest {
			t.Fatalf("terminal recovery notice must reject %s: status=%d body=%s", action, response.Code, response.Body.String())
		}
	}
	current := application.currentCastStatus()
	remaining := application.currentCastQueue()
	if current.Title != "Healthy One" || len(remaining.Items) != 1 || remaining.Items[0].Title != "Healthy Two" {
		t.Fatalf("stale recovery notice changed healthy playback: current=%+v queue=%+v", current, remaining)
	}
}

func TestCastReceiverStateChangesNotifyDLNAEventSubscribers(t *testing.T) {
	t.Parallel()

	application := newCastTestApp(t)
	handler := application.Routes()
	start := doCastTestRequest(t, handler, http.MethodPost, "/api/cast/start", map[string]any{
		"url":   "https://example.com/event-state.mp4",
		"title": "Event State",
	})
	if start.Code != http.StatusOK {
		t.Fatalf("start status=%d body=%s", start.Code, start.Body.String())
	}
	var status CastStatus
	decodeCastTestJSON(t, start.Body, &status)

	subscribe := httptest.NewRequest("SUBSCRIBE", "/dlna/event/avtransport", nil)
	subscribe.RemoteAddr = "127.0.0.1:12345"
	subscribe.Header.Set("CALLBACK", "<http://127.0.0.1:1/dlna-events>")
	subscribe.Header.Set("NT", "upnp:event")
	subscribe.Header.Set("TIMEOUT", "Second-120")
	rec := httptest.NewRecorder()
	handler.ServeHTTP(rec, subscribe)
	if rec.Code != http.StatusOK {
		t.Fatalf("subscribe status=%d body=%s", rec.Code, rec.Body.String())
	}
	sid := rec.Header().Get("SID")

	playing := doCastTestRequest(t, handler, http.MethodPost, "/api/cast/receiver", map[string]any{
		"id":              status.ID,
		"status":          "playing",
		"positionSeconds": 3,
		"durationSeconds": 90,
	})
	if playing.Code != http.StatusOK {
		t.Fatalf("playing status=%d body=%s", playing.Code, playing.Body.String())
	}
	application.dlnaEventMu.Lock()
	sub := application.dlnaEventSubscriptions[sid]
	application.dlnaEventMu.Unlock()
	if sub.Seq != 1 {
		t.Fatalf("receiver state change should notify AVTransport subscribers, seq=%d", sub.Seq)
	}
	body := dlnaEventPropertySet("AVTransport", application.currentCastStatus(), 50, false)
	if !strings.Contains(body, "PLAYING") || !strings.Contains(body, "https://example.com/event-state.mp4") {
		t.Fatalf("event body missing receiver playback state: %s", body)
	}

	progressOnly := doCastTestRequest(t, handler, http.MethodPost, "/api/cast/receiver", map[string]any{
		"id":              status.ID,
		"positionSeconds": 8,
	})
	if progressOnly.Code != http.StatusOK {
		t.Fatalf("progress status=%d body=%s", progressOnly.Code, progressOnly.Body.String())
	}
	application.dlnaEventMu.Lock()
	sub = application.dlnaEventSubscriptions[sid]
	application.dlnaEventMu.Unlock()
	if sub.Seq != 1 {
		t.Fatalf("position-only heartbeats should not spam AVTransport events, seq=%d", sub.Seq)
	}
}

func TestDLNAEventSubscribeLifecycleAndPayload(t *testing.T) {
	t.Parallel()

	application := newCastTestApp(t)
	handler := application.Routes()
	start := doCastTestRequest(t, handler, http.MethodPost, "/api/cast/start", map[string]any{
		"url":   "https://example.com/event.mp4",
		"title": "Event Video",
	})
	if start.Code != http.StatusOK {
		t.Fatalf("start status=%d body=%s", start.Code, start.Body.String())
	}

	subscribe := httptest.NewRequest("SUBSCRIBE", "/dlna/event/avtransport", nil)
	subscribe.RemoteAddr = "127.0.0.1:12345"
	subscribe.Header.Set("CALLBACK", "<http://127.0.0.1:1/dlna-events>")
	subscribe.Header.Set("NT", "upnp:event")
	subscribe.Header.Set("TIMEOUT", "Second-120")
	rec := httptest.NewRecorder()
	handler.ServeHTTP(rec, subscribe)
	if rec.Code != http.StatusOK {
		t.Fatalf("subscribe status=%d body=%s", rec.Code, rec.Body.String())
	}
	sid := rec.Header().Get("SID")
	if sid == "" || rec.Header().Get("TIMEOUT") != "Second-120" {
		t.Fatalf("missing subscription headers: SID=%q TIMEOUT=%q", sid, rec.Header().Get("TIMEOUT"))
	}
	application.dlnaEventMu.Lock()
	sub, ok := application.dlnaEventSubscriptions[sid]
	application.dlnaEventMu.Unlock()
	if !ok || sub.Service != "AVTransport" || len(sub.Callbacks) != 1 {
		t.Fatalf("subscription not stored correctly: ok=%v sub=%+v", ok, sub)
	}
	body := dlnaEventPropertySet("AVTransport", application.currentCastStatus(), 50, false)
	if !strings.Contains(body, "LastChange") || !strings.Contains(body, "TRANSITIONING") || !strings.Contains(body, "https://example.com/event.mp4") {
		t.Fatalf("initial event body missing cast state: %s", body)
	}

	renew := httptest.NewRequest("SUBSCRIBE", "/dlna/event/avtransport", nil)
	renew.RemoteAddr = "127.0.0.1:12345"
	renew.Header.Set("SID", sid)
	renew.Header.Set("TIMEOUT", "Second-240")
	renewRec := httptest.NewRecorder()
	handler.ServeHTTP(renewRec, renew)
	if renewRec.Code != http.StatusOK || renewRec.Header().Get("TIMEOUT") != "Second-240" {
		t.Fatalf("renew status=%d timeout=%q body=%s", renewRec.Code, renewRec.Header().Get("TIMEOUT"), renewRec.Body.String())
	}

	unsubscribe := httptest.NewRequest("UNSUBSCRIBE", "/dlna/event/avtransport", nil)
	unsubscribe.RemoteAddr = "127.0.0.1:12345"
	unsubscribe.Header.Set("SID", sid)
	unsubscribeRec := httptest.NewRecorder()
	handler.ServeHTTP(unsubscribeRec, unsubscribe)
	if unsubscribeRec.Code != http.StatusOK {
		t.Fatalf("unsubscribe status=%d body=%s", unsubscribeRec.Code, unsubscribeRec.Body.String())
	}
}

func TestHostAndBootstrapIncludeCastCompatibilityInfo(t *testing.T) {
	t.Parallel()

	application := newCastTestApp(t)
	handler := application.Routes()
	application.handleSSDPMessage(nil, &net.UDPAddr{IP: net.ParseIP("192.0.2.20"), Port: 1900}, strings.Join([]string{
		"M-SEARCH * HTTP/1.1",
		"HOST: 239.255.255.250:1900",
		`MAN: "ssdp:discover"`,
		"MX: 2",
		"ST: ssdp:all",
		"USER-AGENT: test-control-point/1.0",
		"",
		"",
	}, "\r\n"))
	descriptionRec := doCastTestRequest(t, handler, http.MethodGet, "/dlna/description.xml", nil)
	if descriptionRec.Code != http.StatusOK {
		t.Fatalf("description status=%d body=%s", descriptionRec.Code, descriptionRec.Body.String())
	}
	protocolRec := doDLNAConnectionTestRequest(t, handler, "GetProtocolInfo", `<u:GetProtocolInfo xmlns:u="urn:schemas-upnp-org:service:ConnectionManager:1"></u:GetProtocolInfo>`)
	if protocolRec.Code != http.StatusOK {
		t.Fatalf("protocol status=%d body=%s", protocolRec.Code, protocolRec.Body.String())
	}

	hostRec := doCastTestRequest(t, handler, http.MethodGet, "/api/host", nil)
	if hostRec.Code != http.StatusOK {
		t.Fatalf("host status=%d body=%s", hostRec.Code, hostRec.Body.String())
	}
	var host hostResponse
	decodeCastTestJSON(t, hostRec.Body, &host)
	assertCastCompatibilityInfo(t, application, host.CastCompatibility)

	bootstrapRec := doCastTestRequest(t, handler, http.MethodGet, "/api/bootstrap", nil)
	if bootstrapRec.Code != http.StatusOK {
		t.Fatalf("bootstrap status=%d body=%s", bootstrapRec.Code, bootstrapRec.Body.String())
	}
	var bootstrap bootstrapResponse
	decodeCastTestJSON(t, bootstrapRec.Body, &bootstrap)
	assertCastCompatibilityInfo(t, application, bootstrap.CastCompatibility)

	compatRec := doCastTestRequest(t, handler, http.MethodGet, "/api/cast/compatibility", nil)
	if compatRec.Code != http.StatusOK {
		t.Fatalf("compatibility status=%d body=%s", compatRec.Code, compatRec.Body.String())
	}
	var compatibility CastCompatibilityInfo
	decodeCastTestJSON(t, compatRec.Body, &compatibility)
	assertCastCompatibilityInfo(t, application, compatibility)
}

func TestCastCompatibilityAnnounceSendsAlive(t *testing.T) {
	t.Parallel()

	application := newCastTestApp(t)
	application.Close()
	handler := application.Routes()
	sender := &fakeSSDPConn{}

	application.dlnaMu.Lock()
	application.dlnaConn = sender
	application.dlnaGroup = &net.UDPAddr{IP: net.ParseIP("239.255.255.250"), Port: 1900}
	application.dlnaStatus = "DLNA / DIAL SSDP 已启动"
	application.dlnaMu.Unlock()

	rec := doCastTestRequest(t, handler, http.MethodPost, "/api/cast/compatibility/announce", nil)
	if rec.Code != http.StatusOK {
		t.Fatalf("announce status=%d body=%s", rec.Code, rec.Body.String())
	}
	var info CastCompatibilityInfo
	decodeCastTestJSON(t, rec.Body, &info)
	expectedWrites := len(ssdpAdvertiseTargets(application.dlnaUUID, application.dialUUID)) * ssdpAliveBurstCount
	if info.LastSSDPAnnounce == nil || info.LastSSDPAnnounce.Actor != "桌面端" || info.LastSSDPAnnounce.Targets != expectedWrites {
		t.Fatalf("unexpected announce info: %+v", info.LastSSDPAnnounce)
	}
	if sender.writes != expectedWrites {
		t.Fatalf("expected %d alive writes, got %d", expectedWrites, sender.writes)
	}
	if !info.SSDPAvailable {
		t.Fatalf("SSDP should remain available after announce: %+v", info)
	}
}

func TestCastCompatibilityAnnounceUnavailable(t *testing.T) {
	t.Parallel()

	application := newCastTestApp(t)
	application.Close()
	handler := application.Routes()
	application.dlnaMu.Lock()
	application.dlnaConn = nil
	application.dlnaGroup = nil
	application.dlnaStatus = "DLNA / DIAL SSDP 不可用：test"
	application.dlnaMu.Unlock()

	rec := doCastTestRequest(t, handler, http.MethodPost, "/api/cast/compatibility/announce", nil)
	if rec.Code != http.StatusServiceUnavailable || !strings.Contains(rec.Body.String(), "SSDP 不可用") {
		t.Fatalf("announce unavailable status=%d body=%s", rec.Code, rec.Body.String())
	}
}

type fakeSSDPConn struct {
	writes int
	closed int
}

func (f *fakeSSDPConn) WriteToUDP(packet []byte, _ *net.UDPAddr) (int, error) {
	f.writes++
	return len(packet), nil
}

func (f *fakeSSDPConn) Close() error {
	f.closed++
	return nil
}

func assertCastCompatibilityInfo(t *testing.T, application *App, info CastCompatibilityInfo) {
	t.Helper()
	if !info.DIALAvailable || info.UUID != application.dlnaUUID || info.Status == "" {
		t.Fatalf("unexpected cast compatibility info: %+v", info)
	}
	if info.DLNADescriptionURL != application.primaryURL+"/dlna/description.xml" {
		t.Fatalf("unexpected DLNA description URL: %+v", info)
	}
	if info.DIALDescriptionURL != application.primaryURL+"/dial/description.xml" || info.DIALAppURL != application.primaryURL+"/dial/apps/CAATV" {
		t.Fatalf("unexpected DIAL URLs: %+v", info)
	}
	if !stringSliceContains(info.Services, "MediaRenderer") || !stringSliceContains(info.Services, "Bilibili NirvanaControl / NVA") || !stringSliceContains(info.Services, "DIAL") {
		t.Fatalf("missing advertised services: %+v", info.Services)
	}
	if !castRouteExists(info.Routes, "caatv-cast") || !castRouteExists(info.Routes, "browser-helper") || !castRouteExists(info.Routes, "dlna") || !castRouteExists(info.Routes, "bilibili-nva") || !castRouteExists(info.Routes, "dial") {
		t.Fatalf("missing cast compatibility routes: %+v", info.Routes)
	}
	if info.LastSSDPSearch == nil || info.LastSSDPSearch.ST != "ssdp:all" || !info.LastSSDPSearch.Matched || info.LastSSDPSearch.Responses == 0 || info.LastSSDPSearch.RemoteAddr == "" {
		t.Fatalf("missing last SSDP search info: %+v", info.LastSSDPSearch)
	}
	if info.LastSSDPSearch.LocationURL != application.primaryURL+"/dlna/description.xml" || info.LastSSDPSearch.ResponseErrors != 0 {
		t.Fatalf("unexpected SSDP response diagnostics: %+v", info.LastSSDPSearch)
	}
	if !stringSliceContains(info.LastSSDPSearch.ResponseLocations, application.primaryURL+"/dlna/description.xml") || !stringSliceContains(info.LastSSDPSearch.ResponseLocations, application.primaryURL+"/dial/description.xml") {
		t.Fatalf("missing SSDP response locations: %+v", info.LastSSDPSearch)
	}
	if info.LastSSDPSearch.MAN != "ssdp:discover" || info.LastSSDPSearch.MX != "2" || info.LastSSDPSearch.UserAgent != "test-control-point/1.0" {
		t.Fatalf("missing SSDP request metadata: %+v", info.LastSSDPSearch)
	}
	if len(info.RecentSSDPSearches) == 0 || info.RecentSSDPSearches[len(info.RecentSSDPSearches)-1].ST != info.LastSSDPSearch.ST {
		t.Fatalf("missing recent SSDP search history: %+v", info.RecentSSDPSearches)
	}
	if info.LastDLNAHTTPRequest == nil || info.LastDLNAHTTPRequest.Path == "" || info.LastDLNAHTTPRequest.Action == "" {
		t.Fatalf("missing last DLNA HTTP request info: %+v", info.LastDLNAHTTPRequest)
	}
	if len(info.RecentDLNAHTTPRequests) == 0 || info.RecentDLNAHTTPRequests[len(info.RecentDLNAHTTPRequests)-1].Path != info.LastDLNAHTTPRequest.Path {
		t.Fatalf("missing recent DLNA HTTP request history: %+v", info.RecentDLNAHTTPRequests)
	}
}

func castRouteExists(routes []CastRouteInfo, id string) bool {
	for _, route := range routes {
		if route.ID == id && route.Label != "" && route.UseCase != "" && route.Boundary != "" {
			return true
		}
	}
	return false
}

func stringSliceContains(items []string, needle string) bool {
	for _, item := range items {
		if item == needle {
			return true
		}
	}
	return false
}

func TestCastReceiverWatchdogRecoversDeadReceiver(t *testing.T) {
	t.Parallel()

	executor := &recordingExecutor{}
	application := newMacroTestApp(t, executor)
	handler := application.Routes()

	start := doCastTestRequest(t, handler, http.MethodPost, "/api/cast/start", map[string]any{
		"url":   "https://example.com/movie.mp4",
		"title": "Watchdog Movie",
		"mode":  "media",
	})
	if start.Code != http.StatusOK {
		t.Fatalf("start status=%d body=%s", start.Code, start.Body.String())
	}
	var status CastStatus
	decodeCastTestJSON(t, start.Body, &status)

	heartbeat := doCastTestRequest(t, handler, http.MethodPost, "/api/cast/receiver", map[string]any{
		"id":              status.ID,
		"status":          "playing",
		"positionSeconds": 30,
		"durationSeconds": 120,
	})
	if heartbeat.Code != http.StatusOK {
		t.Fatalf("heartbeat status=%d body=%s", heartbeat.Code, heartbeat.Body.String())
	}

	now := time.Now()
	if application.recoverCastReceiverIfNeeded(context.Background(), now) {
		t.Fatal("watchdog should not recover a receiver that is still reporting heartbeats")
	}

	application.castMu.Lock()
	application.castSession.ReceiverUpdatedAt = now.Add(-castReceiverRecoverAfter - time.Second)
	application.castMu.Unlock()

	if !application.recoverCastReceiverIfNeeded(context.Background(), now) {
		t.Fatal("watchdog should relaunch a receiver that went silent")
	}
	if application.recoverCastReceiverIfNeeded(context.Background(), now) {
		t.Fatal("watchdog should respect the relaunch cooldown")
	}

	// Initial launch on cast start, plus exactly one watchdog recovery launch.
	executor.assertCalls(t, []string{"tv:cast-receiver:f11", "tv:cast-receiver:f11"})
}

func newCastTestApp(t *testing.T) *App {
	t.Helper()
	return newCastTestAppWithExecutor(t, control.NewNoopExecutor(log.New(io.Discard, "", 0)))
}

func newCastTestAppWithExecutor(t *testing.T, executor control.Executor) *App {
	t.Helper()
	stateStore, err := store.New(filepath.Join(t.TempDir(), "state.json"))
	if err != nil {
		t.Fatalf("store: %v", err)
	}
	application, err := New(Options{
		DisableNetworkServices: true,
		Addr:                   "127.0.0.1:4545",
		DeviceName:             "CAATV Test",
		Store:                  stateStore,
		Executor:               executor,
		Logger:                 log.New(io.Discard, "", 0),
		Assets:                 ui.Files,
	})
	if err != nil {
		t.Fatalf("app: %v", err)
	}
	t.Cleanup(application.Close)
	return application
}

func doCastTestRequest(t *testing.T, handler http.Handler, method, path string, body any) *httptest.ResponseRecorder {
	t.Helper()
	var reader io.Reader
	if body != nil {
		payload, err := json.Marshal(body)
		if err != nil {
			t.Fatalf("marshal: %v", err)
		}
		reader = bytes.NewReader(payload)
	}
	req := httptest.NewRequest(method, path, reader)
	req.RemoteAddr = "127.0.0.1:12345"
	if body != nil {
		req.Header.Set("Content-Type", "application/json")
	}
	rec := httptest.NewRecorder()
	handler.ServeHTTP(rec, req)
	return rec
}

func doDLNATestRequest(t *testing.T, handler http.Handler, action, body string) *httptest.ResponseRecorder {
	t.Helper()
	return doDLNATestRequestWithSOAPAction(t, handler, action, "urn:schemas-upnp-org:service:AVTransport:1", body)
}

func doDLNATestRequestWithSOAPAction(t *testing.T, handler http.Handler, action, serviceType, body string) *httptest.ResponseRecorder {
	t.Helper()
	envelope := `<?xml version="1.0" encoding="utf-8"?><s:Envelope xmlns:s="http://schemas.xmlsoap.org/soap/envelope/"><s:Body>` + body + `</s:Body></s:Envelope>`
	req := httptest.NewRequest(http.MethodPost, "/dlna/control/avtransport", strings.NewReader(envelope))
	req.RemoteAddr = "127.0.0.1:12345"
	req.Header.Set("Content-Type", `text/xml; charset="utf-8"`)
	req.Header.Set("SOAPAction", `"`+serviceType+`#`+action+`"`)
	rec := httptest.NewRecorder()
	handler.ServeHTTP(rec, req)
	return rec
}

func doDLNARenderingTestRequest(t *testing.T, handler http.Handler, action, body string) *httptest.ResponseRecorder {
	t.Helper()
	envelope := `<?xml version="1.0" encoding="utf-8"?><s:Envelope xmlns:s="http://schemas.xmlsoap.org/soap/envelope/"><s:Body>` + body + `</s:Body></s:Envelope>`
	req := httptest.NewRequest(http.MethodPost, "/dlna/control/renderingcontrol", strings.NewReader(envelope))
	req.RemoteAddr = "127.0.0.1:12345"
	req.Header.Set("Content-Type", `text/xml; charset="utf-8"`)
	req.Header.Set("SOAPAction", `"urn:schemas-upnp-org:service:RenderingControl:1#`+action+`"`)
	rec := httptest.NewRecorder()
	handler.ServeHTTP(rec, req)
	return rec
}

func doDLNAConnectionTestRequest(t *testing.T, handler http.Handler, action, body string) *httptest.ResponseRecorder {
	t.Helper()
	return doDLNAConnectionTestRequestWithSOAPAction(t, handler, action, "urn:schemas-upnp-org:service:ConnectionManager:1", body)
}

func doDLNAConnectionTestRequestWithSOAPAction(t *testing.T, handler http.Handler, action, serviceType, body string) *httptest.ResponseRecorder {
	t.Helper()
	envelope := `<?xml version="1.0" encoding="utf-8"?><s:Envelope xmlns:s="http://schemas.xmlsoap.org/soap/envelope/"><s:Body>` + body + `</s:Body></s:Envelope>`
	req := httptest.NewRequest(http.MethodPost, "/dlna/control/connectionmanager", strings.NewReader(envelope))
	req.RemoteAddr = "127.0.0.1:12345"
	req.Header.Set("Content-Type", `text/xml; charset="utf-8"`)
	req.Header.Set("SOAPAction", `"`+serviceType+`#`+action+`"`)
	rec := httptest.NewRecorder()
	handler.ServeHTTP(rec, req)
	return rec
}

func doDLNARegistrarTestRequest(t *testing.T, handler http.Handler, action, body string) *httptest.ResponseRecorder {
	t.Helper()
	envelope := `<?xml version="1.0" encoding="utf-8"?><s:Envelope xmlns:s="http://schemas.xmlsoap.org/soap/envelope/"><s:Body>` + body + `</s:Body></s:Envelope>`
	req := httptest.NewRequest(http.MethodPost, "/dlna/control/x-ms-mediareceiverregistrar", strings.NewReader(envelope))
	req.RemoteAddr = "127.0.0.1:12345"
	req.Header.Set("Content-Type", `text/xml; charset="utf-8"`)
	req.Header.Set("SOAPAction", `"`+msMediaReceiverRegistrarType+`#`+action+`"`)
	rec := httptest.NewRecorder()
	handler.ServeHTTP(rec, req)
	return rec
}

type roundTripFunc func(*http.Request) (*http.Response, error)

func (f roundTripFunc) RoundTrip(r *http.Request) (*http.Response, error) {
	return f(r)
}

func withCastProbeClient(t *testing.T, transport http.RoundTripper) {
	t.Helper()
	previous := newCastProbeHTTPClient
	newCastProbeHTTPClient = func() *http.Client {
		return &http.Client{Transport: transport}
	}
	t.Cleanup(func() {
		newCastProbeHTTPClient = previous
	})
}

func decodeCastTestJSON(t *testing.T, reader io.Reader, target any) {
	t.Helper()
	if err := json.NewDecoder(reader).Decode(target); err != nil {
		t.Fatalf("decode json: %v", err)
	}
}
