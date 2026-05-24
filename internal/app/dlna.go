package app

import (
	"bytes"
	"crypto/sha1"
	"encoding/hex"
	"encoding/xml"
	"fmt"
	"io"
	"net"
	"net/http"
	"runtime"
	"strings"
	"time"
)

const ssdpAddress = "239.255.255.250:1900"

func stableDLNAUUID(deviceName, primaryURL string) string {
	sum := sha1.Sum([]byte("caatv-dlna|" + deviceName + "|" + primaryURL))
	hexValue := hex.EncodeToString(sum[:])
	return fmt.Sprintf("%s-%s-%s-%s-%s", hexValue[:8], hexValue[8:12], hexValue[12:16], hexValue[16:20], hexValue[20:32])
}

func (a *App) startDLNAResponder() {
	group, err := net.ResolveUDPAddr("udp4", ssdpAddress)
	if err != nil {
		a.logger.Printf("dlna ssdp unavailable: %v", err)
		return
	}
	conn, err := net.ListenMulticastUDP("udp4", nil, group)
	if err != nil {
		a.logger.Printf("dlna ssdp unavailable: %v", err)
		return
	}
	_ = conn.SetReadBuffer(8192)
	a.logEvent("DLNA MediaRenderer 发现服务已启动")

	go func() {
		defer conn.Close()
		buf := make([]byte, 8192)
		for {
			n, remoteAddr, err := conn.ReadFromUDP(buf)
			if err != nil {
				a.logger.Printf("dlna ssdp read failed: %v", err)
				return
			}
			a.handleSSDPMessage(conn, remoteAddr, string(buf[:n]))
		}
	}()
}

func (a *App) handleSSDPMessage(conn *net.UDPConn, remoteAddr *net.UDPAddr, message string) {
	upper := strings.ToUpper(message)
	if !strings.HasPrefix(upper, "M-SEARCH") || !strings.Contains(upper, "SSDP:DISCOVER") {
		return
	}
	st := ssdpHeader(message, "ST")
	if !supportsSSDPType(st) {
		return
	}
	if st == "" {
		st = "ssdp:all"
	}

	response := strings.Join([]string{
		"HTTP/1.1 200 OK",
		"CACHE-CONTROL: max-age=120",
		"EXT:",
		"LOCATION: " + a.primaryURL + "/dlna/description.xml",
		"SERVER: " + runtime.GOOS + "/1.0 UPnP/1.1 CAATV/0.1",
		"ST: " + st,
		"USN: uuid:" + a.dlnaUUID + "::" + st,
		"",
		"",
	}, "\r\n")
	_, _ = conn.WriteToUDP([]byte(response), remoteAddr)
}

func ssdpHeader(message, name string) string {
	name = strings.ToLower(name)
	for _, line := range strings.Split(message, "\n") {
		line = strings.TrimSpace(line)
		key, value, ok := strings.Cut(line, ":")
		if ok && strings.ToLower(strings.TrimSpace(key)) == name {
			return strings.TrimSpace(value)
		}
	}
	return ""
}

func supportsSSDPType(st string) bool {
	value := strings.ToLower(strings.TrimSpace(st))
	return value == "" ||
		value == "ssdp:all" ||
		value == "upnp:rootdevice" ||
		value == "urn:schemas-upnp-org:device:mediarenderer:1" ||
		value == "urn:schemas-upnp-org:service:avtransport:1" ||
		value == "urn:schemas-upnp-org:service:renderingcontrol:1" ||
		strings.HasPrefix(value, "uuid:")
}

func (a *App) handleDLNADescription(w http.ResponseWriter, r *http.Request) {
	w.Header().Set("Content-Type", "text/xml; charset=utf-8")
	body := fmt.Sprintf(`<?xml version="1.0" encoding="utf-8"?>
<root xmlns="urn:schemas-upnp-org:device-1-0">
  <specVersion><major>1</major><minor>0</minor></specVersion>
  <URLBase>%s/</URLBase>
  <device>
    <deviceType>urn:schemas-upnp-org:device:MediaRenderer:1</deviceType>
    <friendlyName>%s</friendlyName>
    <manufacturer>CAATV</manufacturer>
    <modelName>CAATV Cast Receiver</modelName>
    <modelNumber>0.1</modelNumber>
    <UDN>uuid:%s</UDN>
    <serviceList>
      <service>
        <serviceType>urn:schemas-upnp-org:service:AVTransport:1</serviceType>
        <serviceId>urn:upnp-org:serviceId:AVTransport</serviceId>
        <SCPDURL>/dlna/avtransport.xml</SCPDURL>
        <controlURL>/dlna/control/avtransport</controlURL>
        <eventSubURL>/dlna/event/avtransport</eventSubURL>
      </service>
      <service>
        <serviceType>urn:schemas-upnp-org:service:RenderingControl:1</serviceType>
        <serviceId>urn:upnp-org:serviceId:RenderingControl</serviceId>
        <SCPDURL>/dlna/renderingcontrol.xml</SCPDURL>
        <controlURL>/dlna/control/renderingcontrol</controlURL>
        <eventSubURL>/dlna/event/renderingcontrol</eventSubURL>
      </service>
    </serviceList>
  </device>
</root>`, xmlText(a.primaryURL), xmlText(a.deviceName+" Cast"), xmlText(a.dlnaUUID))
	_, _ = w.Write([]byte(body))
}

func (a *App) handleDLNAAVTransportSCPD(w http.ResponseWriter, r *http.Request) {
	w.Header().Set("Content-Type", "text/xml; charset=utf-8")
	_, _ = w.Write([]byte(avTransportSCPD))
}

func (a *App) handleDLNARenderingControlSCPD(w http.ResponseWriter, r *http.Request) {
	w.Header().Set("Content-Type", "text/xml; charset=utf-8")
	_, _ = w.Write([]byte(renderingControlSCPD))
}

func (a *App) handleDLNAAVTransportControl(w http.ResponseWriter, r *http.Request) {
	if r.Method != http.MethodPost {
		http.Error(w, "method not allowed", http.StatusMethodNotAllowed)
		return
	}
	if !isLocalNetworkRequest(r) {
		http.Error(w, "forbidden", http.StatusForbidden)
		return
	}
	body, _ := io.ReadAll(http.MaxBytesReader(w, r.Body, 1<<20))
	action := soapActionName(r.Header.Get("SOAPAction"))
	if action == "" {
		action = detectSOAPAction(body)
	}

	switch action {
	case "SetAVTransportURI":
		currentURI := xmlLocalValue(body, "CurrentURI")
		title := dlnaTitleFromMetadata(xmlLocalValue(body, "CurrentURIMetaData"))
		if currentURI == "" {
			writeSOAPFault(w, "CurrentURI 不能为空")
			return
		}
		if _, err := a.startCast(castStartRequest{URL: currentURI, Title: title, Source: "DLNA"}, "DLNA"); err != nil {
			writeSOAPFault(w, err.Error())
			return
		}
		writeSOAPResponse(w, "AVTransport", action, "")
	case "Play":
		_, _ = a.controlCast(r.Context(), castControlRequest{Action: "resume"})
		writeSOAPResponse(w, "AVTransport", action, "")
	case "Pause":
		_, _ = a.controlCast(r.Context(), castControlRequest{Action: "pause"})
		writeSOAPResponse(w, "AVTransport", action, "")
	case "Stop":
		a.stopCast("DLNA")
		writeSOAPResponse(w, "AVTransport", action, "")
	case "Seek":
		target := xmlLocalValue(body, "Target")
		if target != "" {
			a.castMu.Lock()
			if a.castSession.Active {
				a.castSession.CommandSeq++
				a.castSession.Command = "seek"
				a.castSession.Status = "playing"
				a.castSession.UpdatedAt = time.Now()
			}
			a.castMu.Unlock()
			a.logEvent("DLNA 进度跳转请求：%s", target)
		}
		writeSOAPResponse(w, "AVTransport", action, "")
	case "GetTransportInfo":
		status := "STOPPED"
		if a.currentCastStatus().Active {
			status = "PLAYING"
		}
		writeSOAPResponse(w, "AVTransport", action, "<CurrentTransportState>"+status+"</CurrentTransportState><CurrentTransportStatus>OK</CurrentTransportStatus><CurrentSpeed>1</CurrentSpeed>")
	case "GetPositionInfo":
		status := a.currentCastStatus()
		payload := "<Track>1</Track><TrackDuration>00:00:00</TrackDuration><TrackMetaData></TrackMetaData><TrackURI>" + xmlText(status.URL) + "</TrackURI><RelTime>00:00:00</RelTime><AbsTime>00:00:00</AbsTime><RelCount>0</RelCount><AbsCount>0</AbsCount>"
		writeSOAPResponse(w, "AVTransport", action, payload)
	default:
		writeSOAPResponse(w, "AVTransport", action, "")
	}
}

func (a *App) handleDLNARenderingControl(w http.ResponseWriter, r *http.Request) {
	if r.Method != http.MethodPost {
		http.Error(w, "method not allowed", http.StatusMethodNotAllowed)
		return
	}
	if !isLocalNetworkRequest(r) {
		http.Error(w, "forbidden", http.StatusForbidden)
		return
	}
	body, _ := io.ReadAll(http.MaxBytesReader(w, r.Body, 1<<20))
	action := soapActionName(r.Header.Get("SOAPAction"))
	if action == "" {
		action = detectSOAPAction(body)
	}
	switch action {
	case "GetVolume":
		writeSOAPResponse(w, "RenderingControl", action, "<CurrentVolume>50</CurrentVolume>")
	case "SetVolume":
		a.logEvent("DLNA 音量设置请求：%s", xmlLocalValue(body, "DesiredVolume"))
		writeSOAPResponse(w, "RenderingControl", action, "")
	case "GetMute":
		writeSOAPResponse(w, "RenderingControl", action, "<CurrentMute>0</CurrentMute>")
	case "SetMute":
		_, _ = a.controlCast(r.Context(), castControlRequest{Action: "mute"})
		writeSOAPResponse(w, "RenderingControl", action, "")
	default:
		writeSOAPResponse(w, "RenderingControl", action, "")
	}
}

func soapActionName(header string) string {
	value := strings.Trim(strings.TrimSpace(header), `"`)
	if idx := strings.LastIndex(value, "#"); idx >= 0 && idx < len(value)-1 {
		return value[idx+1:]
	}
	return ""
}

func detectSOAPAction(body []byte) string {
	decoder := xml.NewDecoder(bytes.NewReader(body))
	for {
		token, err := decoder.Token()
		if err != nil {
			return ""
		}
		if start, ok := token.(xml.StartElement); ok {
			name := start.Name.Local
			if name != "Envelope" && name != "Body" {
				return name
			}
		}
	}
}

func xmlLocalValue(body []byte, local string) string {
	decoder := xml.NewDecoder(bytes.NewReader(body))
	for {
		token, err := decoder.Token()
		if err != nil {
			return ""
		}
		if start, ok := token.(xml.StartElement); ok && start.Name.Local == local {
			var value string
			if err := decoder.DecodeElement(&value, &start); err == nil {
				return strings.TrimSpace(value)
			}
			return ""
		}
	}
}

func dlnaTitleFromMetadata(metadata string) string {
	if metadata == "" {
		return ""
	}
	title := xmlLocalValue([]byte(metadata), "title")
	if title != "" {
		return title
	}
	return ""
}

func writeSOAPResponse(w http.ResponseWriter, service, action, payload string) {
	w.Header().Set("Content-Type", `text/xml; charset="utf-8"`)
	response := fmt.Sprintf(`<?xml version="1.0" encoding="utf-8"?>
<s:Envelope xmlns:s="http://schemas.xmlsoap.org/soap/envelope/" s:encodingStyle="http://schemas.xmlsoap.org/soap/encoding/">
  <s:Body>
    <u:%sResponse xmlns:u="urn:schemas-upnp-org:service:%s:1">%s</u:%sResponse>
  </s:Body>
</s:Envelope>`, action, service, payload, action)
	_, _ = w.Write([]byte(response))
}

func writeSOAPFault(w http.ResponseWriter, message string) {
	w.Header().Set("Content-Type", `text/xml; charset="utf-8"`)
	w.WriteHeader(http.StatusInternalServerError)
	_, _ = w.Write([]byte(`<?xml version="1.0" encoding="utf-8"?>
<s:Envelope xmlns:s="http://schemas.xmlsoap.org/soap/envelope/">
  <s:Body>
    <s:Fault>
      <faultcode>s:Client</faultcode>
      <faultstring>` + xmlText(message) + `</faultstring>
    </s:Fault>
  </s:Body>
</s:Envelope>`))
}

func xmlText(value string) string {
	var b bytes.Buffer
	_ = xml.EscapeText(&b, []byte(value))
	return b.String()
}

const avTransportSCPD = `<?xml version="1.0" encoding="utf-8"?>
<scpd xmlns="urn:schemas-upnp-org:service-1-0">
  <specVersion><major>1</major><minor>0</minor></specVersion>
  <actionList>
    <action><name>SetAVTransportURI</name></action>
    <action><name>Play</name></action>
    <action><name>Pause</name></action>
    <action><name>Stop</name></action>
    <action><name>Seek</name></action>
    <action><name>GetTransportInfo</name></action>
    <action><name>GetPositionInfo</name></action>
  </actionList>
  <serviceStateTable>
    <stateVariable sendEvents="no"><name>TransportState</name><dataType>string</dataType></stateVariable>
    <stateVariable sendEvents="no"><name>TransportStatus</name><dataType>string</dataType></stateVariable>
    <stateVariable sendEvents="no"><name>CurrentURI</name><dataType>string</dataType></stateVariable>
  </serviceStateTable>
</scpd>`

const renderingControlSCPD = `<?xml version="1.0" encoding="utf-8"?>
<scpd xmlns="urn:schemas-upnp-org:service-1-0">
  <specVersion><major>1</major><minor>0</minor></specVersion>
  <actionList>
    <action><name>GetVolume</name></action>
    <action><name>SetVolume</name></action>
    <action><name>GetMute</name></action>
    <action><name>SetMute</name></action>
  </actionList>
  <serviceStateTable>
    <stateVariable sendEvents="no"><name>Volume</name><dataType>ui2</dataType></stateVariable>
    <stateVariable sendEvents="no"><name>Mute</name><dataType>boolean</dataType></stateVariable>
  </serviceStateTable>
</scpd>`
