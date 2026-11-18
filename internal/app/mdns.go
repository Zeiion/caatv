package app

import (
	"crypto/sha1"
	"encoding/binary"
	"encoding/hex"
	"fmt"
	"net"
	"net/url"
	"sort"
	"strconv"
	"strings"
	"time"
	"unicode"
)

const (
	mdnsAddress       = "224.0.0.251:5353"
	mdnsServiceName   = "_caatv._tcp.local"
	fcastServiceName  = "_fcast._tcp.local"
	mdnsServicesQuery = "_services._dns-sd._udp.local"

	dnsTypeA   = 1
	dnsTypePTR = 12
	dnsTypeTXT = 16
	dnsTypeSRV = 33
	dnsTypeANY = 255
	dnsClassIN = 1
)

type mdnsPacket struct {
	Questions []mdnsQuestion
	Records   []mdnsRecord
}

type mdnsQuestion struct {
	Name  string
	Type  uint16
	Class uint16
}

type mdnsRecord struct {
	Name   string
	Type   uint16
	Class  uint16
	TTL    uint32
	PTR    string
	Target string
	Port   int
	TXT    map[string]string
	A      net.IP
}

type mdnsServiceInfo struct {
	ID         string
	Service    string
	Instance   string
	Host       string
	Port       int
	IP         net.IP
	PrimaryURL string
	TXT        map[string]string
}

func stableMDNSID(deviceName, primaryURL string) string {
	sum := sha1.Sum([]byte("caatv-mdns|" + deviceName + "|" + primaryURL))
	return hex.EncodeToString(sum[:8])
}

func (a *App) startMDNSResponder() {
	group, err := net.ResolveUDPAddr("udp4", mdnsAddress)
	if err != nil {
		a.setMDNSStatus("Bonjour 不可用：" + err.Error())
		a.logger.Printf("mdns unavailable: %v", err)
		return
	}
	conn, err := net.ListenMulticastUDP("udp4", nil, group)
	if err != nil {
		a.setMDNSStatus("Bonjour 不可用：" + err.Error())
		a.logger.Printf("mdns unavailable: %v", err)
		return
	}
	_ = conn.SetReadBuffer(8192)
	a.mdnsMu.Lock()
	a.mdnsConn = conn
	a.mdnsStatus = "Bonjour 已启动"
	a.mdnsMu.Unlock()
	a.logEvent("Bonjour 自动发现服务已启动")

	a.sendMDNSAnnouncement()
	a.sendMDNSQuery()

	go func() {
		announceTicker := time.NewTicker(15 * time.Second)
		queryTicker := time.NewTicker(45 * time.Second)
		defer announceTicker.Stop()
		defer queryTicker.Stop()
		for {
			select {
			case <-announceTicker.C:
				a.sendMDNSAnnouncement()
			case <-queryTicker.C:
				a.sendMDNSQuery()
			case <-a.done:
				return
			}
		}
	}()

	go func() {
		defer conn.Close()
		buf := make([]byte, 8192)
		for {
			n, remoteAddr, err := conn.ReadFromUDP(buf)
			if err != nil {
				select {
				case <-a.done:
					return
				default:
				}
				a.mdnsMu.Lock()
				if a.mdnsConn == conn {
					a.mdnsConn = nil
				}
				a.mdnsStatus = "Bonjour 读取失败：" + err.Error()
				a.mdnsMu.Unlock()
				a.logger.Printf("mdns read failed: %v", err)
				return
			}
			a.handleMDNSPacket(conn, remoteAddr, append([]byte(nil), buf[:n]...))
		}
	}()
}

func (a *App) setMDNSStatus(status string) {
	a.mdnsMu.Lock()
	defer a.mdnsMu.Unlock()
	a.mdnsStatus = status
}

func (a *App) sendMDNSAnnouncement() {
	a.writeMDNSPacket(a.buildMDNSAnnouncementPacket())
}

func (a *App) sendMDNSQuery() {
	a.writeMDNSPacket(buildMDNSQueryPacket(mdnsServiceName, dnsTypePTR))
}

func (a *App) sendMDNSGoodbye(conn *net.UDPConn) {
	packet := a.buildMDNSGoodbyePacket()
	if len(packet) == 0 || conn == nil {
		return
	}
	group, err := net.ResolveUDPAddr("udp4", mdnsAddress)
	if err != nil {
		return
	}
	_, _ = conn.WriteToUDP(packet, group)
}

func (a *App) writeMDNSPacket(packet []byte) {
	if len(packet) == 0 {
		return
	}
	group, err := net.ResolveUDPAddr("udp4", mdnsAddress)
	if err != nil {
		return
	}
	a.mdnsMu.RLock()
	conn := a.mdnsConn
	a.mdnsMu.RUnlock()
	if conn != nil {
		_, _ = conn.WriteToUDP(packet, group)
		return
	}
	tmpConn, err := net.DialUDP("udp4", nil, group)
	if err != nil {
		return
	}
	defer tmpConn.Close()
	_, _ = tmpConn.Write(packet)
}

func (a *App) handleMDNSPacket(conn *net.UDPConn, remoteAddr *net.UDPAddr, data []byte) {
	packet, err := parseMDNSPacket(data)
	if err != nil {
		return
	}
	a.consumeMDNSPacket(packet)
	if response, ok := a.buildMDNSResponsePacket(packet); ok && conn != nil && remoteAddr != nil {
		_, _ = conn.WriteToUDP(response, remoteAddr)
	}
}

func (a *App) buildMDNSResponsePacket(packet mdnsPacket) ([]byte, bool) {
	includeEnum := false
	shouldRespond := false
	infos := a.mdnsServiceInfos()
	for _, question := range packet.Questions {
		name := normalizeDNSName(question.Name)
		qtype := question.Type
		matchesType := qtype == dnsTypeANY || qtype == dnsTypePTR || qtype == dnsTypeSRV || qtype == dnsTypeTXT || qtype == dnsTypeA
		switch name {
		case mdnsServicesQuery:
			includeEnum = true
			shouldRespond = true
		default:
			for _, info := range infos {
				if name == normalizeDNSName(info.Service) || name == normalizeDNSName(info.Instance) || name == normalizeDNSName(info.Host) {
					if matchesType {
						shouldRespond = true
					}
				}
			}
		}
	}
	if !shouldRespond {
		return nil, false
	}
	return a.buildMDNSResponseRecords(includeEnum), true
}

func (a *App) buildMDNSAnnouncementPacket() []byte {
	return a.buildMDNSResponseRecords(false)
}

func (a *App) buildMDNSGoodbyePacket() []byte {
	return a.buildMDNSResponseRecordsWithTTL(false, 0)
}

func (a *App) buildMDNSResponseRecords(includeEnum bool) []byte {
	return a.buildMDNSResponseRecordsWithTTL(includeEnum, 120)
}

func (a *App) buildMDNSResponseRecordsWithTTL(includeEnum bool, ttl uint32) []byte {
	records := [][]byte{}
	for _, info := range a.mdnsServiceInfos() {
		if includeEnum {
			records = append(records, buildPTRRecord(mdnsServicesQuery, ttl, info.Service))
		}
		records = append(records,
			buildPTRRecord(info.Service, ttl, info.Instance),
			buildSRVRecord(info.Instance, ttl, info.Port, info.Host),
			buildTXTRecord(info.Instance, ttl, info.TXT),
		)
		if info.IP != nil {
			records = append(records, buildARecord(info.Host, ttl, info.IP))
		}
	}
	packet := buildDNSHeader(0x8400, 0, len(records))
	return append(packet, joinBytes(records)...)
}

func buildMDNSQueryPacket(name string, qtype uint16) []byte {
	question := appendDNSName(nil, name)
	question = binary.BigEndian.AppendUint16(question, qtype)
	question = binary.BigEndian.AppendUint16(question, dnsClassIN)
	packet := buildDNSHeader(0, 1, 0)
	return append(packet, question...)
}

func (a *App) consumeMDNSPacket(packet mdnsPacket) {
	ptrInstances := map[string]bool{}
	srvByInstance := map[string]mdnsRecord{}
	txtByInstance := map[string]map[string]string{}
	aByHost := map[string]net.IP{}
	expiredInstances := map[string]bool{}

	for _, record := range packet.Records {
		name := normalizeDNSName(record.Name)
		switch record.Type {
		case dnsTypePTR:
			if name == mdnsServiceName && record.PTR != "" {
				instance := normalizeDNSName(record.PTR)
				if record.TTL == 0 {
					expiredInstances[instance] = true
				}
				ptrInstances[instance] = true
			}
		case dnsTypeSRV:
			if strings.HasSuffix(name, "."+mdnsServiceName) && record.Target != "" {
				if record.TTL == 0 {
					expiredInstances[name] = true
				}
				srvByInstance[name] = record
				ptrInstances[name] = true
			}
		case dnsTypeTXT:
			if strings.HasSuffix(name, "."+mdnsServiceName) {
				if record.TTL == 0 {
					expiredInstances[name] = true
				}
				txtByInstance[name] = record.TXT
				ptrInstances[name] = true
			}
		case dnsTypeA:
			if record.A != nil {
				aByHost[name] = record.A
			}
		}
	}

	now := time.Now()
	a.mdnsMu.Lock()
	defer a.mdnsMu.Unlock()
	for instance := range expiredInstances {
		txt := txtByInstance[instance]
		id := strings.TrimSpace(txt["id"])
		if id == "" {
			id = instance
		}
		if id != "" && id != a.mdnsID {
			delete(a.mdnsDevices, id)
		}
		delete(ptrInstances, instance)
	}
	for instance := range ptrInstances {
		srv := srvByInstance[instance]
		txt := txtByInstance[instance]
		id := strings.TrimSpace(txt["id"])
		if id == "" {
			id = instance
		}
		if id == a.mdnsID {
			continue
		}
		name := strings.TrimSpace(txt["device"])
		if name == "" {
			name = strings.TrimSuffix(instance, "."+mdnsServiceName)
		}
		host := normalizeDNSName(srv.Target)
		ip := aByHost[host]
		address := ""
		if ip != nil {
			address = ip.String()
		}
		port := srv.Port
		primaryURL := strings.TrimSpace(txt["url"])
		if primaryURL == "" && port > 0 {
			targetHost := address
			if targetHost == "" {
				targetHost = strings.TrimSuffix(host, ".")
			}
			if targetHost != "" {
				primaryURL = fmt.Sprintf("http://%s:%d/remote", targetHost, port)
			}
		}
		urls := []string{}
		if primaryURL != "" {
			urls = append(urls, primaryURL)
		}
		a.mdnsDevices[id] = DiscoveryDevice{
			ID:         id,
			Name:       name,
			Hostname:   strings.TrimSuffix(host, "."),
			Address:    address,
			Port:       port,
			PrimaryURL: primaryURL,
			URLs:       urls,
			Source:     "Bonjour",
			LastSeen:   now,
		}
	}
	a.pruneDiscoveryLocked(now)
}

func (a *App) currentDiscovery() DiscoveryInfo {
	a.mdnsMu.Lock()
	defer a.mdnsMu.Unlock()
	a.pruneDiscoveryLocked(time.Now())
	devices := make([]DiscoveryDevice, 0, len(a.mdnsDevices))
	for _, device := range a.mdnsDevices {
		devices = append(devices, device)
	}
	sort.Slice(devices, func(i, j int) bool {
		if !devices[i].LastSeen.Equal(devices[j].LastSeen) {
			return devices[i].LastSeen.After(devices[j].LastSeen)
		}
		return devices[i].Name < devices[j].Name
	})
	return DiscoveryInfo{
		Available: a.mdnsConn != nil,
		Status:    a.mdnsStatus,
		Devices:   devices,
	}
}

func (a *App) pruneDiscoveryLocked(now time.Time) {
	for id, device := range a.mdnsDevices {
		if now.Sub(device.LastSeen) > 10*time.Minute {
			delete(a.mdnsDevices, id)
		}
	}
}

func (a *App) mdnsServiceInfo() mdnsServiceInfo {
	port, _ := strconv.Atoi(parsePort(a.addr))
	if port == 0 {
		port = 4545
	}
	host := "caatv-" + a.mdnsID + ".local"
	baseURL := a.PrimaryRemoteURL()
	primaryURL := baseURL + "/remote"
	ip := primaryURLIP(baseURL)
	return mdnsServiceInfo{
		ID:         a.mdnsID,
		Service:    mdnsServiceName,
		Instance:   sanitizeMDNSLabel(a.deviceName) + "." + mdnsServiceName,
		Host:       host,
		Port:       port,
		IP:         ip,
		PrimaryURL: primaryURL,
		TXT: map[string]string{
			"id":     a.mdnsID,
			"device": a.deviceName,
			"proto":  "caatv",
			"path":   "/remote",
			"api":    "/api/bootstrap",
			"url":    primaryURL,
			"host":   baseURL + "/host",
			"cast":   baseURL + "/cast",
			"ver":    "2",
		},
	}
}

func (a *App) mdnsServiceInfos() []mdnsServiceInfo {
	caatv := a.mdnsServiceInfo()
	fcast := caatv
	fcast.Service = fcastServiceName
	fcast.Instance = sanitizeMDNSLabel(a.deviceName) + "." + fcastServiceName
	fcast.Port = fcastPort
	fcast.TXT = map[string]string{
		"version":    strconv.Itoa(fcastProtocolVersion),
		"appName":    "CAATV",
		"appVersion": "0.1.0",
	}
	return []mdnsServiceInfo{caatv, fcast}
}

func primaryURLIP(rawURL string) net.IP {
	parsed, err := url.Parse(rawURL)
	if err != nil {
		return nil
	}
	host := parsed.Hostname()
	ip := net.ParseIP(host)
	if ip == nil {
		return nil
	}
	return ip.To4()
}

func parseMDNSPacket(data []byte) (mdnsPacket, error) {
	if len(data) < 12 {
		return mdnsPacket{}, fmt.Errorf("short dns packet")
	}
	qdCount := int(binary.BigEndian.Uint16(data[4:6]))
	anCount := int(binary.BigEndian.Uint16(data[6:8]))
	nsCount := int(binary.BigEndian.Uint16(data[8:10]))
	arCount := int(binary.BigEndian.Uint16(data[10:12]))
	offset := 12
	packet := mdnsPacket{}
	for i := 0; i < qdCount; i++ {
		name, next, err := readDNSName(data, offset)
		if err != nil {
			return mdnsPacket{}, err
		}
		if next+4 > len(data) {
			return mdnsPacket{}, fmt.Errorf("short dns question")
		}
		packet.Questions = append(packet.Questions, mdnsQuestion{
			Name:  name,
			Type:  binary.BigEndian.Uint16(data[next : next+2]),
			Class: binary.BigEndian.Uint16(data[next+2 : next+4]),
		})
		offset = next + 4
	}
	for i := 0; i < anCount+nsCount+arCount; i++ {
		record, next, err := readDNSRecord(data, offset)
		if err != nil {
			return mdnsPacket{}, err
		}
		packet.Records = append(packet.Records, record)
		offset = next
	}
	return packet, nil
}

func readDNSRecord(data []byte, offset int) (mdnsRecord, int, error) {
	name, next, err := readDNSName(data, offset)
	if err != nil {
		return mdnsRecord{}, 0, err
	}
	if next+10 > len(data) {
		return mdnsRecord{}, 0, fmt.Errorf("short dns record")
	}
	record := mdnsRecord{
		Name:  name,
		Type:  binary.BigEndian.Uint16(data[next : next+2]),
		Class: binary.BigEndian.Uint16(data[next+2 : next+4]),
		TTL:   binary.BigEndian.Uint32(data[next+4 : next+8]),
	}
	dataLen := int(binary.BigEndian.Uint16(data[next+8 : next+10]))
	dataStart := next + 10
	dataEnd := dataStart + dataLen
	if dataEnd > len(data) {
		return mdnsRecord{}, 0, fmt.Errorf("short dns record data")
	}
	switch record.Type {
	case dnsTypePTR:
		record.PTR, _, _ = readDNSName(data, dataStart)
	case dnsTypeSRV:
		if dataLen >= 6 {
			record.Port = int(binary.BigEndian.Uint16(data[dataStart+4 : dataStart+6]))
			record.Target, _, _ = readDNSName(data, dataStart+6)
		}
	case dnsTypeTXT:
		record.TXT = parseDNSTXT(data[dataStart:dataEnd])
	case dnsTypeA:
		if dataLen == 4 {
			record.A = append(net.IP(nil), data[dataStart:dataEnd]...)
		}
	}
	return record, dataEnd, nil
}

func readDNSName(data []byte, offset int) (string, int, error) {
	labels := []string{}
	originalNext := offset
	jumped := false
	for jumps := 0; jumps < 32; jumps++ {
		if offset >= len(data) {
			return "", 0, fmt.Errorf("dns name out of bounds")
		}
		length := int(data[offset])
		if length&0xC0 == 0xC0 {
			if offset+1 >= len(data) {
				return "", 0, fmt.Errorf("dns pointer out of bounds")
			}
			pointer := int(binary.BigEndian.Uint16(data[offset:offset+2]) & 0x3FFF)
			if !jumped {
				originalNext = offset + 2
				jumped = true
			}
			offset = pointer
			continue
		}
		if length == 0 {
			if !jumped {
				originalNext = offset + 1
			}
			return strings.Join(labels, "."), originalNext, nil
		}
		offset++
		if offset+length > len(data) {
			return "", 0, fmt.Errorf("dns label out of bounds")
		}
		labels = append(labels, string(data[offset:offset+length]))
		offset += length
	}
	return "", 0, fmt.Errorf("dns name pointer loop")
}

func parseDNSTXT(data []byte) map[string]string {
	out := map[string]string{}
	for offset := 0; offset < len(data); {
		length := int(data[offset])
		offset++
		if offset+length > len(data) {
			break
		}
		item := string(data[offset : offset+length])
		offset += length
		key, value, ok := strings.Cut(item, "=")
		if ok {
			out[strings.TrimSpace(key)] = strings.TrimSpace(value)
		}
	}
	return out
}

func buildDNSHeader(flags uint16, questions, answers int) []byte {
	header := make([]byte, 12)
	binary.BigEndian.PutUint16(header[2:4], flags)
	binary.BigEndian.PutUint16(header[4:6], uint16(questions))
	binary.BigEndian.PutUint16(header[6:8], uint16(answers))
	return header
}

func joinBytes(items [][]byte) []byte {
	out := []byte{}
	for _, item := range items {
		out = append(out, item...)
	}
	return out
}

func buildPTRRecord(name string, ttl uint32, target string) []byte {
	data := appendDNSName(nil, target)
	return buildDNSRecord(name, dnsTypePTR, ttl, data)
}

func buildSRVRecord(name string, ttl uint32, port int, target string) []byte {
	data := make([]byte, 6)
	binary.BigEndian.PutUint16(data[4:6], uint16(port))
	data = appendDNSName(data, target)
	return buildDNSRecord(name, dnsTypeSRV, ttl, data)
}

func buildTXTRecord(name string, ttl uint32, values map[string]string) []byte {
	keys := make([]string, 0, len(values))
	for key := range values {
		keys = append(keys, key)
	}
	sort.Strings(keys)
	data := []byte{}
	for _, key := range keys {
		item := key + "=" + values[key]
		if len(item) > 255 {
			item = item[:255]
		}
		data = append(data, byte(len(item)))
		data = append(data, item...)
	}
	return buildDNSRecord(name, dnsTypeTXT, ttl, data)
}

func buildARecord(name string, ttl uint32, ip net.IP) []byte {
	ip4 := ip.To4()
	if ip4 == nil {
		return nil
	}
	return buildDNSRecord(name, dnsTypeA, ttl, ip4)
}

func buildDNSRecord(name string, recordType uint16, ttl uint32, data []byte) []byte {
	record := appendDNSName(nil, name)
	record = binary.BigEndian.AppendUint16(record, recordType)
	record = binary.BigEndian.AppendUint16(record, dnsClassIN|0x8000)
	record = binary.BigEndian.AppendUint32(record, ttl)
	record = binary.BigEndian.AppendUint16(record, uint16(len(data)))
	record = append(record, data...)
	return record
}

func appendDNSName(out []byte, name string) []byte {
	name = strings.Trim(normalizeDNSName(name), ".")
	if name == "" {
		return append(out, 0)
	}
	for _, label := range strings.Split(name, ".") {
		if label == "" {
			continue
		}
		if len(label) > 63 {
			label = label[:63]
		}
		out = append(out, byte(len(label)))
		out = append(out, label...)
	}
	return append(out, 0)
}

func normalizeDNSName(name string) string {
	return strings.ToLower(strings.Trim(strings.TrimSpace(name), "."))
}

func sanitizeMDNSLabel(value string) string {
	value = strings.TrimSpace(value)
	if value == "" {
		return "CAATV"
	}
	var builder strings.Builder
	for _, char := range value {
		switch {
		case char == '.' || char == '/':
			builder.WriteRune('-')
		case unicode.IsControl(char):
			continue
		default:
			builder.WriteRune(char)
		}
		if builder.Len() >= 48 {
			break
		}
	}
	out := strings.TrimSpace(builder.String())
	if out == "" {
		return "CAATV"
	}
	return out
}
