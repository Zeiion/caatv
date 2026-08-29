package app

import (
	"net"
	"net/http"
	"strings"
	"testing"
	"time"
)

func TestMDNSResponseAdvertisesCAATVService(t *testing.T) {
	t.Parallel()

	application := newCastTestApp(t)
	query, err := parseMDNSPacket(buildMDNSQueryPacket(mdnsServiceName, dnsTypePTR))
	if err != nil {
		t.Fatalf("parse query: %v", err)
	}
	response, ok := application.buildMDNSResponsePacket(query)
	if !ok {
		t.Fatal("expected mdns response")
	}
	packet, err := parseMDNSPacket(response)
	if err != nil {
		t.Fatalf("parse response: %v", err)
	}

	var hasPTR, hasSRV, hasTXT bool
	for _, record := range packet.Records {
		switch record.Type {
		case dnsTypePTR:
			hasPTR = hasPTR || (normalizeDNSName(record.Name) == mdnsServiceName && stringsHasSuffix(record.PTR, "."+mdnsServiceName))
		case dnsTypeSRV:
			hasSRV = hasSRV || (record.Port == 4545 && stringsHasSuffix(record.Name, "."+mdnsServiceName))
		case dnsTypeTXT:
			hasTXT = hasTXT || (record.TXT["id"] == application.mdnsID &&
				record.TXT["proto"] == "caatv" &&
				record.TXT["path"] == "/remote" &&
				record.TXT["api"] == "/api/bootstrap" &&
				record.TXT["ver"] == "2" &&
				record.TXT["url"] != "")
		}
	}
	if !hasPTR || !hasSRV || !hasTXT {
		t.Fatalf("missing mdns records ptr=%t srv=%t txt=%t records=%+v", hasPTR, hasSRV, hasTXT, packet.Records)
	}
}

func TestMDNSResponseAdvertisesFCastV3(t *testing.T) {
	t.Parallel()
	application := newCastTestApp(t)
	query, err := parseMDNSPacket(buildMDNSQueryPacket(fcastServiceName, dnsTypePTR))
	if err != nil {
		t.Fatal(err)
	}
	response, ok := application.buildMDNSResponsePacket(query)
	if !ok {
		t.Fatal("expected FCast mDNS response")
	}
	packet, err := parseMDNSPacket(response)
	if err != nil {
		t.Fatal(err)
	}
	var ptr, srv, txt bool
	for _, record := range packet.Records {
		ptr = ptr || (record.Type == dnsTypePTR && normalizeDNSName(record.Name) == fcastServiceName)
		srv = srv || (record.Type == dnsTypeSRV && record.Port == fcastPort && stringsHasSuffix(record.Name, "."+fcastServiceName))
		txt = txt || (record.Type == dnsTypeTXT && record.TXT["version"] == "3" && record.TXT["appName"] == "CAATV")
	}
	if !ptr || !srv || !txt {
		t.Fatalf("missing FCast records ptr=%t srv=%t txt=%t records=%+v", ptr, srv, txt, packet.Records)
	}
}

func TestMDNSDiscoveryCachesRemoteCAATVDevice(t *testing.T) {
	t.Parallel()

	application := newCastTestApp(t)
	instance := "Living Room._caatv._tcp.local"
	host := "caatv-living.local"
	records := [][]byte{
		buildPTRRecord(mdnsServiceName, 120, instance),
		buildSRVRecord(instance, 120, 4545, host),
		buildTXTRecord(instance, 120, map[string]string{
			"id":     "remote-host",
			"device": "Living Room PC",
			"url":    "http://192.168.50.24:4545/remote",
		}),
		buildARecord(host, 120, net.ParseIP("192.168.50.24")),
	}
	packetBytes := append(buildDNSHeader(0x8400, 0, len(records)), joinBytes(records)...)
	packet, err := parseMDNSPacket(packetBytes)
	if err != nil {
		t.Fatalf("parse packet: %v", err)
	}
	application.consumeMDNSPacket(packet)

	discovery := application.currentDiscovery()
	if len(discovery.Devices) != 1 {
		t.Fatalf("expected one discovery device: %+v", discovery)
	}
	device := discovery.Devices[0]
	if device.ID != "remote-host" || device.Name != "Living Room PC" || device.Address != "192.168.50.24" || device.PrimaryURL == "" {
		t.Fatalf("unexpected discovery device: %+v", device)
	}
}

func TestMDNSGoodbyeUsesZeroTTLRecords(t *testing.T) {
	t.Parallel()

	application := newCastTestApp(t)
	packet, err := parseMDNSPacket(application.buildMDNSGoodbyePacket())
	if err != nil {
		t.Fatalf("parse goodbye: %v", err)
	}
	if len(packet.Records) == 0 {
		t.Fatal("expected goodbye records")
	}
	for _, record := range packet.Records {
		if record.TTL != 0 {
			t.Fatalf("goodbye record should use ttl=0: %+v", record)
		}
	}
}

func TestMDNSDiscoveryRemovesRemoteCAATVDeviceOnGoodbye(t *testing.T) {
	t.Parallel()

	application := newCastTestApp(t)
	instance := "Living Room._caatv._tcp.local"
	host := "caatv-living.local"
	records := [][]byte{
		buildPTRRecord(mdnsServiceName, 120, instance),
		buildSRVRecord(instance, 120, 4545, host),
		buildTXTRecord(instance, 120, map[string]string{
			"id":     "remote-host",
			"device": "Living Room PC",
			"url":    "http://192.168.50.24:4545/remote",
		}),
		buildARecord(host, 120, net.ParseIP("192.168.50.24")),
	}
	packetBytes := append(buildDNSHeader(0x8400, 0, len(records)), joinBytes(records)...)
	packet, err := parseMDNSPacket(packetBytes)
	if err != nil {
		t.Fatalf("parse packet: %v", err)
	}
	application.consumeMDNSPacket(packet)
	if len(application.currentDiscovery().Devices) != 1 {
		t.Fatalf("expected cached remote device before goodbye")
	}

	goodbyeRecords := [][]byte{
		buildPTRRecord(mdnsServiceName, 0, instance),
		buildSRVRecord(instance, 0, 4545, host),
		buildTXTRecord(instance, 0, map[string]string{
			"id":     "remote-host",
			"device": "Living Room PC",
			"url":    "http://192.168.50.24:4545/remote",
		}),
	}
	goodbyeBytes := append(buildDNSHeader(0x8400, 0, len(goodbyeRecords)), joinBytes(goodbyeRecords)...)
	goodbye, err := parseMDNSPacket(goodbyeBytes)
	if err != nil {
		t.Fatalf("parse goodbye: %v", err)
	}
	application.consumeMDNSPacket(goodbye)
	if discovery := application.currentDiscovery(); len(discovery.Devices) != 0 {
		t.Fatalf("expected goodbye to remove remote device: %+v", discovery)
	}
}

func TestDiscoveryEndpointReturnsCachedDevices(t *testing.T) {
	t.Parallel()

	application := newCastTestApp(t)
	handler := application.Routes()
	application.mdnsMu.Lock()
	application.mdnsDevices["remote-host"] = DiscoveryDevice{
		ID:         "remote-host",
		Name:       "Living Room PC",
		PrimaryURL: "http://192.168.50.24:4545/remote",
		Source:     "Bonjour",
		LastSeen:   time.Now(),
	}
	application.mdnsMu.Unlock()

	response := doJSONTestRequest(t, handler, http.MethodGet, "/api/discovery", "", nil)
	if response.Code != http.StatusOK {
		t.Fatalf("discovery status=%d body=%s", response.Code, response.Body.String())
	}
	var discovery DiscoveryInfo
	decodeCastTestJSON(t, response.Body, &discovery)
	if len(discovery.Devices) != 1 || discovery.Devices[0].ID != "remote-host" {
		t.Fatalf("unexpected discovery response: %+v", discovery)
	}
}

func TestBootstrapIncludesHostIDAndDiscovery(t *testing.T) {
	t.Parallel()

	application := newCastTestApp(t)
	handler := application.Routes()
	application.mdnsMu.Lock()
	application.mdnsDevices["remote-host"] = DiscoveryDevice{
		ID:         "remote-host",
		Name:       "Bedroom PC",
		PrimaryURL: "http://192.168.50.25:4545/remote",
		Source:     "Bonjour",
		LastSeen:   time.Now(),
	}
	application.mdnsMu.Unlock()

	response := doJSONTestRequest(t, handler, http.MethodGet, "/api/bootstrap", "", nil)
	if response.Code != http.StatusOK {
		t.Fatalf("bootstrap status=%d body=%s", response.Code, response.Body.String())
	}
	var bootstrap bootstrapResponse
	decodeCastTestJSON(t, response.Body, &bootstrap)
	if bootstrap.HostID != application.mdnsID {
		t.Fatalf("expected host id %q, got %q", application.mdnsID, bootstrap.HostID)
	}
	if len(bootstrap.Discovery.Devices) != 1 || bootstrap.Discovery.Devices[0].ID != "remote-host" {
		t.Fatalf("unexpected bootstrap discovery: %+v", bootstrap.Discovery)
	}
}

func stringsHasSuffix(value, suffix string) bool {
	return strings.HasSuffix(normalizeDNSName(value), normalizeDNSName(suffix))
}
