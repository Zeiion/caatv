package app

import (
	"net"
	"net/http"
	"sync/atomic"
	"testing"
)

func TestAddressChangeUpdatesDiscoveryWithoutChangingIdentity(t *testing.T) {
	a := newCastTestApp(t)
	id := a.mdnsID
	var current atomic.Value
	current.Store([]string{"http://192.168.1.9:4545"})
	a.networkURLs = func() []string { return current.Load().([]string) }
	before := a.mdnsServiceInfo()
	current.Store([]string{"http://192.168.1.42:4545"})
	after := a.mdnsServiceInfo()
	if before.ID != id || after.ID != id || before.Host != after.Host {
		t.Fatal("DHCP change changed receiver identity or DNS hostname")
	}
	if after.PrimaryURL != "http://192.168.1.42:4545/remote" || !after.IP.Equal(net.ParseIP("192.168.1.42")) {
		t.Fatalf("discovery kept stale address: %+v", after)
	}
	packet, err := parseMDNSPacket(a.buildMDNSAnnouncementPacket())
	if err != nil {
		t.Fatal(err)
	}
	found := false
	for _, r := range packet.Records {
		if r.Type == dnsTypeA && r.A.Equal(net.ParseIP("192.168.1.9")) {
			t.Fatal("stale address announced")
		}
		if r.Type == dnsTypeA && r.A.Equal(after.IP) {
			found = true
		}
	}
	if !found {
		t.Fatal("new address not announced")
	}
	response := doJSONTestRequest(t, a.Routes(), http.MethodGet, "/api/bootstrap", "", nil)
	var bootstrap bootstrapResponse
	decodeCastTestJSON(t, response.Body, &bootstrap)
	if bootstrap.HostID != id || bootstrap.PrimaryURL != "http://192.168.1.42:4545" {
		t.Fatalf("bootstrap does not follow current receiver: %+v", bootstrap)
	}
}
