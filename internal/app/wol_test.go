package app

import (
	"bytes"
	"context"
	"net/http"
	"testing"

	"caatv/internal/store"
)

func TestWakeMagicPacketRepeatsMAC(t *testing.T) {
	t.Parallel()

	packet, err := buildWakeMagicPacket("AA-BB-CC-DD-EE-FF")
	if err != nil {
		t.Fatalf("build packet: %v", err)
	}
	if len(packet) != 102 {
		t.Fatalf("unexpected packet length: %d", len(packet))
	}
	if !bytes.Equal(packet[:6], []byte{0xff, 0xff, 0xff, 0xff, 0xff, 0xff}) {
		t.Fatalf("packet header mismatch: %x", packet[:6])
	}
	mac := []byte{0xaa, 0xbb, 0xcc, 0xdd, 0xee, 0xff}
	for offset := 6; offset < len(packet); offset += len(mac) {
		if !bytes.Equal(packet[offset:offset+len(mac)], mac) {
			t.Fatalf("mac mismatch at %d: %x", offset, packet[offset:offset+len(mac)])
		}
	}
}

func TestWakeTargetCreateSendAndDelete(t *testing.T) {
	originalSender := sendWakePacketFunc
	var sentTarget store.WakeTarget
	var sentPacket []byte
	sendWakePacketFunc = func(_ context.Context, target store.WakeTarget) error {
		var err error
		sentTarget = target
		sentPacket, err = buildWakeMagicPacket(target.MAC)
		return err
	}
	defer func() {
		sendWakePacketFunc = originalSender
	}()

	application := newMacroTestApp(t, &recordingExecutor{})
	handler := application.Routes()
	device, err := application.store.PairDevice("Sofa Phone")
	if err != nil {
		t.Fatalf("pair device: %v", err)
	}

	create := doJSONTestRequest(t, handler, http.MethodPost, "/api/wake/targets", device.Token, map[string]any{
		"name":      "客厅电视",
		"mac":       "AA:BB:CC:DD:EE:FF",
		"broadcast": "127.0.0.1",
		"port":      9,
	})
	if create.Code != http.StatusCreated {
		t.Fatalf("create status=%d body=%s", create.Code, create.Body.String())
	}
	var target store.WakeTarget
	decodeCastTestJSON(t, create.Body, &target)
	if target.ID == "" || target.MAC != "AA:BB:CC:DD:EE:FF" || target.Port != 9 {
		t.Fatalf("unexpected target: %+v", target)
	}

	host := doJSONTestRequest(t, handler, http.MethodGet, "/api/host", "", nil)
	if host.Code != http.StatusOK {
		t.Fatalf("host status=%d body=%s", host.Code, host.Body.String())
	}
	var hostInfo hostResponse
	decodeCastTestJSON(t, host.Body, &hostInfo)
	if len(hostInfo.WakeTargets) != 1 || hostInfo.WakeTargets[0].ID != target.ID {
		t.Fatalf("host response missing wake target: %+v", hostInfo.WakeTargets)
	}

	send := doJSONTestRequest(t, handler, http.MethodPost, "/api/wake/send", device.Token, map[string]any{
		"targetId": target.ID,
	})
	if send.Code != http.StatusOK {
		t.Fatalf("send status=%d body=%s", send.Code, send.Body.String())
	}
	if sentTarget.ID != target.ID || sentTarget.Broadcast != "127.0.0.1" {
		t.Fatalf("unexpected sent target: %+v", sentTarget)
	}
	if len(sentPacket) != 102 {
		t.Fatalf("did not build magic packet: len=%d data=%x", len(sentPacket), sentPacket)
	}
	if saved, ok := application.store.FindWakeTarget(target.ID); !ok || saved.LastUsedAt.IsZero() {
		t.Fatalf("wake target was not marked used: ok=%t target=%+v", ok, saved)
	}

	remove := doJSONTestRequest(t, handler, http.MethodPost, "/api/wake/targets/delete", device.Token, map[string]any{
		"id": target.ID,
	})
	if remove.Code != http.StatusOK {
		t.Fatalf("delete status=%d body=%s", remove.Code, remove.Body.String())
	}
}

func TestWakeTargetRejectsInvalidMAC(t *testing.T) {
	t.Parallel()

	application := newMacroTestApp(t, &recordingExecutor{})
	handler := application.Routes()
	device, err := application.store.PairDevice("Sofa Phone")
	if err != nil {
		t.Fatalf("pair device: %v", err)
	}

	create := doJSONTestRequest(t, handler, http.MethodPost, "/api/wake/targets", device.Token, map[string]any{
		"name": "坏目标",
		"mac":  "not-a-mac",
	})
	if create.Code != http.StatusBadRequest {
		t.Fatalf("expected bad request, got status=%d body=%s", create.Code, create.Body.String())
	}
}
