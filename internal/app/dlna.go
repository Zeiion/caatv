package app

import (
	"bytes"
	"context"
	"crypto/rand"
	"crypto/sha1"
	"encoding/base64"
	"encoding/hex"
	"encoding/xml"
	"fmt"
	"image"
	"image/color"
	"image/png"
	"io"
	"net"
	"net/http"
	"net/url"
	"path"
	"runtime"
	"sort"
	"strconv"
	"strings"
	"time"

	"golang.org/x/net/ipv4"
)

const (
	ssdpAddress                     = "239.255.255.250:1900"
	ssdpAliveInterval               = 60 * time.Second
	ssdpAliveBurstCount             = 3
	ssdpAliveBurstInterval          = 200 * time.Millisecond
	ssdpAnnounceRequestTimeout      = 500 * time.Millisecond
	ssdpWriteTimeout                = 2 * time.Second
	ssdpMaxAgeSeconds               = 1800
	ssdpMulticastTTL                = 2
	ssdpRecentSearchLimit           = 48
	ssdpBootID                      = 1
	ssdpConfigID                    = 1
	dlnaRecentHTTPRequestLimit      = 48
	defaultDLNAEventTimeoutSeconds  = 1800
	dlnaMediaRendererDeviceTypeV1   = "urn:schemas-upnp-org:device:MediaRenderer:1"
	dlnaMediaRendererDeviceType     = "urn:schemas-upnp-org:device:MediaRenderer:2"
	dlnaAVTransportServiceType      = "urn:schemas-upnp-org:service:AVTransport:2"
	dlnaRenderingControlServiceType = "urn:schemas-upnp-org:service:RenderingControl:2"
	dlnaConnectionManagerType       = "urn:schemas-upnp-org:service:ConnectionManager:2"
	dlnaDeviceClass                 = "DMR-1.50"
	msMediaReceiverRegistrarType    = "urn:microsoft.com:service:X_MS_MediaReceiverRegistrar:1"
	msMediaReceiverRegistrarName    = "X_MS_MediaReceiverRegistrar"
)

var (
	dlnaIconPNG, _ = base64.StdEncoding.DecodeString("iVBORw0KGgoAAAANSUhEUgAAADAAAAAwCAYAAABXAvmHAAAATElEQVR42u3asQ0AMAgDQTbKZKxPm8xAB9G95AGud9zlBcAkwMlaMQAAAAAAAAAAAAAAAAAAAAAAAAAAAAAAAAAAAAAAgD8AvhIA/R5Y0hg7pJIAuQAAAABJRU5ErkJggg==")
	dlnaIcon120PNG = renderDLNAIconPNG(120)
)

type dlnaEventSubscription struct {
	SID            string
	Service        string
	Callbacks      []string
	TimeoutSeconds int
	ExpiresAt      time.Time
	Seq            uint32
}

type ssdpPacketConn interface {
	WriteToUDP([]byte, *net.UDPAddr) (int, error)
	Close() error
}

type ssdpListener struct {
	Conn  *net.UDPConn
	Label string
}

type ssdpAdvertiseTarget struct {
	ST          string
	UUID        string
	Description string
}

type ssdpMultiConn struct {
	conns []ssdpPacketConn
}

func (m *ssdpMultiConn) WriteToUDP(packet []byte, addr *net.UDPAddr) (int, error) {
	if len(m.conns) == 0 {
		return 0, fmt.Errorf("no SSDP sockets available")
	}
	successes := 0
	var firstErr error
	for _, conn := range m.conns {
		if conn == nil {
			continue
		}
		if _, err := writeSSDPPacket(conn, packet, addr); err != nil {
			if firstErr == nil {
				firstErr = err
			}
			continue
		}
		successes++
	}
	if successes == 0 && firstErr != nil {
		return 0, firstErr
	}
	return len(packet), nil
}

func writeSSDPPacket(conn ssdpPacketConn, packet []byte, addr *net.UDPAddr) (int, error) {
	type writeDeadlineConn interface {
		SetWriteDeadline(time.Time) error
	}
	if deadlineConn, ok := conn.(writeDeadlineConn); ok {
		_ = deadlineConn.SetWriteDeadline(time.Now().Add(ssdpWriteTimeout))
		defer deadlineConn.SetWriteDeadline(time.Time{})
	}
	return conn.WriteToUDP(packet, addr)
}

func (m *ssdpMultiConn) Close() error {
	var firstErr error
	for _, conn := range m.conns {
		if conn == nil {
			continue
		}
		if err := conn.Close(); err != nil && firstErr == nil {
			firstErr = err
		}
	}
	return firstErr
}

func stableDLNAUUID(deviceName, primaryURL string) string {
	return stableDiscoveryUUID("caatv-dlna", deviceName, primaryURL)
}

func stableDIALUUID(deviceName, primaryURL string) string {
	return stableDiscoveryUUID("caatv-dial", deviceName, primaryURL)
}

func stableDiscoveryUUID(namespace, deviceName, primaryURL string) string {
	sum := sha1.Sum([]byte(namespace + "|" + deviceName + "|" + primaryURL))
	value := make([]byte, 16)
	copy(value, sum[:16])
	value[6] = (value[6] & 0x0f) | 0x50
	value[8] = (value[8] & 0x3f) | 0x80
	hexValue := hex.EncodeToString(value)
	return fmt.Sprintf("%s-%s-%s-%s-%s", hexValue[:8], hexValue[8:12], hexValue[12:16], hexValue[16:20], hexValue[20:32])
}

func (a *App) startDLNAResponder() {
	group, err := net.ResolveUDPAddr("udp4", ssdpAddress)
	if err != nil {
		a.setDLNAStatus("DLNA / DIAL SSDP 不可用：" + err.Error())
		a.logger.Printf("dlna ssdp unavailable: %v", err)
		return
	}
	listeners, err := listenSSDP(group)
	if err != nil {
		a.setDLNAStatus("DLNA / DIAL SSDP 不可用：" + err.Error())
		a.logger.Printf("dlna ssdp unavailable: %v", err)
		return
	}
	conns := make([]ssdpPacketConn, 0, len(listeners))
	labels := make([]string, 0, len(listeners))
	for _, listener := range listeners {
		conns = append(conns, listener.Conn)
		labels = append(labels, listener.Label)
		_ = listener.Conn.SetReadBuffer(8192)
	}
	conn := &ssdpMultiConn{conns: conns}
	a.dlnaMu.Lock()
	a.dlnaConn = conn
	a.dlnaGroup = group
	a.dlnaStatus = ssdpStartedStatus(labels)
	a.dlnaMu.Unlock()
	a.logEvent("DLNA MediaRenderer 发现服务已启动：%s", strings.Join(labels, " / "))

	go func() {
		sent, err := a.sendSSDPAliveBurst(conn, group)
		if err != nil {
			a.logger.Printf("dlna ssdp startup alive failed: %v", err)
			return
		}
		a.rememberSSDPAnnounce("系统启动", sent)
	}()
	go func() {
		ticker := time.NewTicker(ssdpAliveInterval)
		defer ticker.Stop()
		for {
			select {
			case <-a.done:
				return
			case <-ticker.C:
				a.sendSSDPAlive(conn, group)
			}
		}
	}()

	for _, listener := range listeners {
		go a.readSSDP(listener.Conn, listener.Label)
	}
}

func listenSSDP(group *net.UDPAddr) ([]ssdpListener, error) {
	interfaces := ssdpMulticastInterfaces()
	listeners := make([]ssdpListener, 0, len(interfaces))
	errors := []string{}
	for _, iface := range interfaces {
		conn, err := net.ListenMulticastUDP("udp4", &iface, group)
		if err != nil {
			errors = append(errors, iface.Name+": "+err.Error())
			continue
		}
		if err := configureSSDPConn(conn, &iface); err != nil {
			_ = conn.Close()
			errors = append(errors, iface.Name+" configure: "+err.Error())
			continue
		}
		listeners = append(listeners, ssdpListener{
			Conn:  conn,
			Label: ssdpInterfaceLabel(iface),
		})
	}
	if len(listeners) > 0 {
		return listeners, nil
	}

	conn, err := net.ListenMulticastUDP("udp4", nil, group)
	if err != nil {
		if len(errors) > 0 {
			return nil, fmt.Errorf("%w; per-interface attempts: %s", err, strings.Join(errors, "; "))
		}
		return nil, err
	}
	if err := configureSSDPConn(conn, nil); err != nil {
		_ = conn.Close()
		return nil, err
	}
	return []ssdpListener{{Conn: conn, Label: "all interfaces"}}, nil
}

func configureSSDPConn(conn *net.UDPConn, iface *net.Interface) error {
	if conn == nil {
		return fmt.Errorf("nil SSDP socket")
	}
	return setSSDPMulticastOptions(conn, iface, ssdpMulticastTTL)
}

// setSSDPMulticastOptions pins outbound SSDP multicast to a known TTL and, when
// known, a specific interface so announcements leave the right NIC on a
// multi-homed host. Loopback is enabled so several CAATV roles on one machine
// still discover each other. x/net/ipv4 handles the per-OS socket details.
func setSSDPMulticastOptions(conn *net.UDPConn, iface *net.Interface, ttl int) error {
	if conn == nil {
		return fmt.Errorf("nil SSDP socket")
	}
	packet := ipv4.NewPacketConn(conn)
	if ttl > 0 {
		if err := packet.SetMulticastTTL(ttl); err != nil {
			return fmt.Errorf("set multicast ttl: %w", err)
		}
	}
	_ = packet.SetMulticastLoopback(true)
	if iface != nil {
		if err := packet.SetMulticastInterface(iface); err != nil {
			return fmt.Errorf("set multicast interface %s: %w", iface.Name, err)
		}
	}
	return nil
}

func ssdpMulticastInterfaces() []net.Interface {
	interfaces, err := net.Interfaces()
	if err != nil {
		return nil
	}
	out := []net.Interface{}
	for _, iface := range interfaces {
		if iface.Flags&net.FlagUp == 0 || iface.Flags&net.FlagLoopback != 0 || iface.Flags&net.FlagMulticast == 0 || iface.Flags&net.FlagPointToPoint != 0 {
			continue
		}
		if len(ssdpInterfaceIPv4s(iface)) == 0 {
			continue
		}
		out = append(out, iface)
	}
	sort.SliceStable(out, func(i, j int) bool {
		return ssdpInterfacePriority(out[i]) < ssdpInterfacePriority(out[j])
	})
	return out
}

func ssdpInterfaceIPv4s(iface net.Interface) []net.IP {
	addrs, err := iface.Addrs()
	if err != nil {
		return nil
	}
	ips := []net.IP{}
	for _, rawAddr := range addrs {
		var ip net.IP
		switch addr := rawAddr.(type) {
		case *net.IPNet:
			ip = addr.IP
		case *net.IPAddr:
			ip = addr.IP
		}
		ip = ip.To4()
		if ip == nil || ip.IsLoopback() {
			continue
		}
		ips = append(ips, ip)
	}
	return ips
}

func ssdpInterfacePriority(iface net.Interface) int {
	priority := 100
	for _, ip := range ssdpInterfaceIPv4s(iface) {
		if current := hostURLPriority("http://" + ip.String() + ":4545"); current < priority {
			priority = current
		}
	}
	return priority
}

func ssdpInterfaceLabel(iface net.Interface) string {
	parts := []string{iface.Name}
	for _, ip := range ssdpInterfaceIPv4s(iface) {
		parts = append(parts, ip.String())
	}
	return strings.Join(parts, " ")
}

func ssdpStartedStatus(labels []string) string {
	if len(labels) > 0 {
		return "DLNA / DIAL SSDP 已启动：" + strings.Join(labels, " / ")
	}
	return "DLNA / DIAL SSDP 已启动"
}

func (a *App) readSSDP(conn *net.UDPConn, label string) {
	if conn == nil {
		return
	}
	buf := make([]byte, 8192)
	for {
		n, remoteAddr, err := conn.ReadFromUDP(buf)
		if err != nil {
			select {
			case <-a.done:
				return
			default:
			}
			a.setDLNAStatus("DLNA / DIAL SSDP 读取失败：" + label + "：" + err.Error())
			a.logger.Printf("dlna ssdp read failed on %s: %v", label, err)
			return
		}
		a.handleSSDPMessage(conn, remoteAddr, string(buf[:n]))
	}
}

func (a *App) setDLNAStatus(status string) {
	a.dlnaMu.Lock()
	a.dlnaStatus = status
	a.dlnaMu.Unlock()
}

func (a *App) currentCastCompatibility() CastCompatibilityInfo {
	a.dlnaMu.Lock()
	status := a.dlnaStatus
	ssdpAvailable := a.dlnaConn != nil
	uuid := a.dlnaUUID
	var lastSearch *SSDPSearchInfo
	if a.dlnaLastSearch != nil {
		search := *a.dlnaLastSearch
		lastSearch = &search
	}
	recentSearches := make([]SSDPSearchInfo, len(a.dlnaRecentSearches))
	copy(recentSearches, a.dlnaRecentSearches)
	var lastHTTPRequest *DLNAHTTPRequestInfo
	if a.dlnaLastHTTPRequest != nil {
		request := *a.dlnaLastHTTPRequest
		lastHTTPRequest = &request
	}
	recentHTTPRequests := make([]DLNAHTTPRequestInfo, len(a.dlnaRecentHTTPRequests))
	copy(recentHTTPRequests, a.dlnaRecentHTTPRequests)
	var lastAnnounce *SSDPAnnounceInfo
	if a.dlnaLastAnnounce != nil {
		announce := *a.dlnaLastAnnounce
		lastAnnounce = &announce
	}
	a.dlnaMu.Unlock()
	if status == "" {
		status = "未启动"
	}

	a.dlnaEventMu.Lock()
	subscribers := len(a.dlnaEventSubscriptions)
	a.dlnaEventMu.Unlock()

	return CastCompatibilityInfo{
		SSDPAvailable:      ssdpAvailable,
		DIALAvailable:      true,
		Status:             status,
		UUID:               uuid,
		DLNADescriptionURL: a.primaryURL + "/dlna/description.xml",
		DIALDescriptionURL: a.primaryURL + "/dial/description.xml",
		DIALApplicationURL: a.primaryURL + "/dial/apps/",
		DIALAppURL:         a.primaryURL + "/dial/apps/CAATV",
		Services: []string{
			"MediaRenderer",
			"AVTransport",
			"RenderingControl",
			"ConnectionManager",
			msMediaReceiverRegistrarName,
			"DIAL",
		},
		Routes: []CastRouteInfo{
			{
				ID:       "caatv-cast",
				Label:    "CAATV Cast 自有内容投屏",
				Status:   "primary",
				UseCase:  "手机提交链接、分享文件或选择收藏，电脑端自主拉取并播放内容。",
				Boundary: "不镜像手机屏幕；登录态、DRM、App 私有播放地址不承诺稳定。",
			},
			{
				ID:       "browser-helper",
				Label:    "桌面浏览器投屏助手",
				Status:   "enhanced",
				UseCase:  "公开视频站网页、B 站分 P / 剧集、页面内 video/audio 候选和播放器状态上报。",
				Boundary: "需要在桌面浏览器注入助手脚本或扩展；HTTPS 页面可能限制局域网 HTTP 上报。",
			},
			{
				ID:       "dlna",
				Label:    "DLNA / UPnP MediaRenderer",
				Status:   boolCastRouteStatus(ssdpAvailable, "compatible", "unavailable"),
				UseCase:  "兼容电视、盒子或第三方控制端的发现、设定媒体、播控、进度和队列基础动作。",
				Boundary: "走局域网 SSDP 组播和 HTTP 接口；控制端预检、网络组播和防火墙会影响发现。",
			},
			{
				ID:       "dial",
				Label:    "DIAL CAATV App",
				Status:   "compatible",
				UseCase:  "支持 DIAL 控制端通过 CAATV app 入口用 URL 启动或停止投屏。",
				Boundary: "不是 YouTube / Netflix 等第三方专有 App 的完整协议兼容。",
			},
		},
		EventSubscribers:       subscribers,
		LastSSDPSearch:         lastSearch,
		RecentSSDPSearches:     recentSearches,
		LastDLNAHTTPRequest:    lastHTTPRequest,
		RecentDLNAHTTPRequests: recentHTTPRequests,
		LastSSDPAnnounce:       lastAnnounce,
	}
}

func boolCastRouteStatus(ok bool, yes, no string) string {
	if ok {
		return yes
	}
	return no
}

func (a *App) announceSSDPAlive(actor string) error {
	a.dlnaMu.Lock()
	conn := a.dlnaConn
	group := a.dlnaGroup
	status := a.dlnaStatus
	a.dlnaMu.Unlock()
	if conn == nil || group == nil {
		if strings.TrimSpace(status) == "" {
			status = "DLNA / DIAL SSDP 未启动"
		}
		if !strings.Contains(status, "SSDP 不可用") {
			status = "DLNA / DIAL SSDP 不可用：" + status
		}
		return fmt.Errorf("%s", status)
	}
	if actor == "" {
		actor = "系统"
	}
	type announceResult struct {
		count int
		err   error
	}
	done := make(chan announceResult, 1)
	go func() {
		count, err := a.sendSSDPAliveBurst(conn, group)
		if err != nil {
			a.logger.Printf("dlna ssdp announce failed: %v", err)
			done <- announceResult{count: count, err: err}
			return
		}
		a.rememberSSDPAnnounce(actor, count)
		a.logEvent("DLNA / DIAL 发现公告已重发：%s", actor)
		done <- announceResult{count: count}
	}()
	select {
	case result := <-done:
		return result.err
	case <-time.After(ssdpAnnounceRequestTimeout):
		a.logEvent("DLNA / DIAL 发现公告已转入后台发送：%s", actor)
		return nil
	}
}

func (a *App) sendSSDPAlive(conn ssdpPacketConn, group *net.UDPAddr) (int, error) {
	sent := 0
	for _, message := range ssdpAliveMessages(a.dlnaUUID, a.dialUUID, a.primaryURL) {
		if _, err := writeSSDPPacket(conn, []byte(message), group); err != nil {
			a.logger.Printf("dlna ssdp alive failed: %v", err)
			return sent, err
		}
		sent++
	}
	return sent, nil
}

func (a *App) sendSSDPAliveBurst(conn ssdpPacketConn, group *net.UDPAddr) (int, error) {
	total := 0
	for i := 0; i < ssdpAliveBurstCount; i++ {
		sent, err := a.sendSSDPAlive(conn, group)
		total += sent
		if err != nil {
			return total, err
		}
		if i+1 < ssdpAliveBurstCount {
			time.Sleep(ssdpAliveBurstInterval)
		}
	}
	return total, nil
}

func (a *App) sendSSDPByebye(conn ssdpPacketConn, group *net.UDPAddr) {
	for _, message := range ssdpByebyeMessages(a.dlnaUUID, a.dialUUID) {
		if _, err := writeSSDPPacket(conn, []byte(message), group); err != nil {
			a.logger.Printf("dlna ssdp byebye failed: %v", err)
			return
		}
	}
}

func (a *App) handleSSDPMessage(conn *net.UDPConn, remoteAddr *net.UDPAddr, message string) {
	upper := strings.ToUpper(message)
	if !strings.HasPrefix(upper, "M-SEARCH") || !strings.Contains(upper, "SSDP:DISCOVER") {
		return
	}
	st := ssdpHeader(message, "ST")
	if !supportsSSDPType(st) {
		a.rememberSSDPSearch(remoteAddr, st, false, 0, 0, "", nil, message)
		return
	}
	if st == "" {
		st = "ssdp:all"
	}

	locationURL := a.ssdpURLForRemote(remoteAddr)
	responses := ssdpSearchResponses(a.dlnaUUID, a.dialUUID, locationURL, st)
	responseLocations := ssdpResponseLocations(responses)
	if conn == nil || remoteAddr == nil {
		a.rememberSSDPSearch(remoteAddr, st, len(responses) > 0, len(responses), 0, firstNonEmpty(responseLocations...), responseLocations, message)
		return
	}
	responseErrors := 0
	for _, response := range responses {
		if _, err := writeSSDPPacket(conn, []byte(response), remoteAddr); err != nil {
			responseErrors++
			a.logger.Printf("dlna ssdp search response failed: %v", err)
		}
	}
	a.rememberSSDPSearch(remoteAddr, st, len(responses) > 0, len(responses), responseErrors, firstNonEmpty(responseLocations...), responseLocations, message)
}

func (a *App) ssdpURLForRemote(remoteAddr *net.UDPAddr) string {
	return ssdpURLForRemoteAddr(a.primaryURL, a.urls, remoteAddr)
}

func ssdpURLForRemoteAddr(primaryURL string, urls []string, remoteAddr *net.UDPAddr) string {
	fallback := strings.TrimSpace(primaryURL)
	if fallback == "" {
		for _, candidate := range urls {
			if strings.TrimSpace(candidate) != "" {
				fallback = strings.TrimSpace(candidate)
				break
			}
		}
	}
	if remoteAddr == nil {
		return fallback
	}
	remoteIP := remoteAddr.IP.To4()
	if remoteIP == nil {
		return fallback
	}
	for _, candidate := range urls {
		candidate = strings.TrimSpace(candidate)
		if candidate == "" {
			continue
		}
		localIP := ssdpURLIPv4(candidate)
		if localIP != nil && sameSSDPInterfaceNetwork(localIP, remoteIP) {
			return candidate
		}
	}
	for _, candidate := range urls {
		candidate = strings.TrimSpace(candidate)
		if candidate == "" {
			continue
		}
		localIP := ssdpURLIPv4(candidate)
		if localIP != nil && sameSSDPLocalNetwork(localIP, remoteIP) {
			return candidate
		}
	}
	return fallback
}

func ssdpURLIPv4(rawURL string) net.IP {
	parsed, err := url.Parse(rawURL)
	if err != nil {
		return nil
	}
	ip := net.ParseIP(parsed.Hostname())
	if ip == nil {
		return nil
	}
	return ip.To4()
}

func sameSSDPInterfaceNetwork(localIP, remoteIP net.IP) bool {
	return sameSSDPNetworkByCIDR(localIP, remoteIP, ssdpLocalIPv4Networks())
}

func sameSSDPNetworkByCIDR(localIP, remoteIP net.IP, networks []net.IPNet) bool {
	local4 := localIP.To4()
	remote4 := remoteIP.To4()
	if local4 == nil || remote4 == nil {
		return false
	}
	for _, network := range networks {
		if network.IP.To4() == nil {
			continue
		}
		if network.Contains(local4) && network.Contains(remote4) {
			return true
		}
	}
	return false
}

func ssdpLocalIPv4Networks() []net.IPNet {
	interfaces, err := net.Interfaces()
	if err != nil {
		return nil
	}
	networks := []net.IPNet{}
	for _, iface := range interfaces {
		if iface.Flags&net.FlagUp == 0 || iface.Flags&net.FlagLoopback != 0 {
			continue
		}
		addrs, err := iface.Addrs()
		if err != nil {
			continue
		}
		for _, rawAddr := range addrs {
			ipNet, ok := rawAddr.(*net.IPNet)
			if !ok || ipNet.IP.To4() == nil || ipNet.IP.IsLoopback() {
				continue
			}
			network := *ipNet
			network.IP = ipNet.IP.Mask(ipNet.Mask)
			networks = append(networks, network)
		}
	}
	return networks
}

func sameSSDPLocalNetwork(a, b net.IP) bool {
	a4 := a.To4()
	b4 := b.To4()
	if a4 == nil || b4 == nil {
		return false
	}
	switch {
	case a4[0] == 192 && a4[1] == 168 && b4[0] == 192 && b4[1] == 168:
		return a4[2] == b4[2]
	case a4[0] == 10 && b4[0] == 10:
		return a4[1] == b4[1] && a4[2] == b4[2]
	case a4[0] == 172 && a4[1] >= 16 && a4[1] <= 31 && b4[0] == 172 && b4[1] >= 16 && b4[1] <= 31:
		return a4[1] == b4[1] && a4[2] == b4[2]
	case a4[0] == 169 && a4[1] == 254 && b4[0] == 169 && b4[1] == 254:
		return a4[2] == b4[2]
	case a4[0] == 100 && a4[1]&0xc0 == 64 && b4[0] == 100 && b4[1]&0xc0 == 64:
		return true
	default:
		return a4.Equal(b4)
	}
}

func (a *App) rememberSSDPSearch(remoteAddr *net.UDPAddr, st string, matched bool, responses, responseErrors int, locationURL string, responseLocations []string, rawMessage ...string) {
	addr := ""
	if remoteAddr != nil {
		addr = remoteAddr.String()
	}
	target := strings.TrimSpace(st)
	if target == "" {
		target = "ssdp:all"
	}
	message := ""
	if len(rawMessage) > 0 {
		message = rawMessage[0]
	}
	info := SSDPSearchInfo{
		At:                time.Now(),
		RemoteAddr:        addr,
		Local:             isLocalRemoteIP(remoteAddrIP(remoteAddr)),
		ST:                target,
		MAN:               strings.Trim(ssdpHeader(message, "MAN"), `"`),
		MX:                ssdpHeader(message, "MX"),
		UserAgent:         firstNonEmpty(ssdpHeader(message, "USER-AGENT"), ssdpHeader(message, "X-User-Agent")),
		Matched:           matched,
		Responses:         responses,
		ResponseErrors:    responseErrors,
		LocationURL:       strings.TrimSpace(locationURL),
		ResponseLocations: append([]string(nil), responseLocations...),
	}
	a.dlnaMu.Lock()
	a.dlnaLastSearch = &info
	a.dlnaRecentSearches = append(a.dlnaRecentSearches, info)
	if len(a.dlnaRecentSearches) > ssdpRecentSearchLimit {
		a.dlnaRecentSearches = append([]SSDPSearchInfo(nil), a.dlnaRecentSearches[len(a.dlnaRecentSearches)-ssdpRecentSearchLimit:]...)
	}
	a.dlnaMu.Unlock()
}

func (a *App) rememberDLNAHTTPRequest(r *http.Request, action string) {
	if r == nil {
		return
	}
	pathValue := ""
	if r.URL != nil {
		pathValue = r.URL.Path
	}
	info := DLNAHTTPRequestInfo{
		At:         time.Now(),
		RemoteAddr: strings.TrimSpace(r.RemoteAddr),
		Local:      isLocalRemoteAddr(r.RemoteAddr),
		Method:     strings.TrimSpace(r.Method),
		Path:       strings.TrimSpace(pathValue),
		Action:     strings.TrimSpace(action),
		UserAgent:  trimDLNAHTTPUserAgent(r.UserAgent()),
	}
	a.dlnaMu.Lock()
	a.dlnaLastHTTPRequest = &info
	a.dlnaRecentHTTPRequests = append(a.dlnaRecentHTTPRequests, info)
	if len(a.dlnaRecentHTTPRequests) > dlnaRecentHTTPRequestLimit {
		a.dlnaRecentHTTPRequests = append([]DLNAHTTPRequestInfo(nil), a.dlnaRecentHTTPRequests[len(a.dlnaRecentHTTPRequests)-dlnaRecentHTTPRequestLimit:]...)
	}
	a.dlnaMu.Unlock()
}

func trimDLNAHTTPUserAgent(value string) string {
	value = strings.TrimSpace(value)
	if len(value) <= 160 {
		return value
	}
	return value[:157] + "..."
}

func remoteAddrIP(remoteAddr *net.UDPAddr) net.IP {
	if remoteAddr == nil {
		return nil
	}
	return remoteAddr.IP
}

func isLocalRemoteAddr(remoteAddr string) bool {
	host, _, err := net.SplitHostPort(strings.TrimSpace(remoteAddr))
	if err != nil {
		host = strings.TrimSpace(remoteAddr)
	}
	return isLocalRemoteIP(net.ParseIP(host))
}

func isLocalRemoteIP(ip net.IP) bool {
	if ip == nil {
		return false
	}
	return ip.IsLoopback() || isLocalInterfaceIP(ip)
}

func (a *App) rememberSSDPAnnounce(actor string, targets int) {
	a.dlnaMu.Lock()
	a.dlnaLastAnnounce = &SSDPAnnounceInfo{
		At:      time.Now(),
		Actor:   strings.TrimSpace(actor),
		Targets: targets,
	}
	a.dlnaMu.Unlock()
}

func ssdpSearchResponses(dlnaUUID, dialUUID, primaryURL, st string) []string {
	target := strings.TrimSpace(st)
	if target == "" || strings.EqualFold(target, "ssdp:all") {
		targets := ssdpAdvertiseTargets(dlnaUUID, dialUUID)
		responses := make([]string, 0, len(targets))
		for _, item := range targets {
			responses = append(responses, ssdpSearchResponseForTarget(primaryURL, item))
		}
		return responses
	}
	responseTarget, ok := ssdpSpecificResponseTarget(dlnaUUID, dialUUID, target)
	if !ok {
		return nil
	}
	return []string{ssdpSearchResponseForTarget(primaryURL, responseTarget)}
}

func ssdpSearchResponse(uuid, primaryURL, st string) string {
	return ssdpSearchResponseForTarget(primaryURL, ssdpAdvertiseTarget{
		ST:          st,
		UUID:        uuid,
		Description: ssdpDescriptionForTarget(st),
	})
}

func ssdpSearchResponseForTarget(primaryURL string, target ssdpAdvertiseTarget) string {
	location, extraHeaders := ssdpLocationAndExtraHeaders(primaryURL, target.Description)
	lines := []string{
		"HTTP/1.1 200 OK",
		"CACHE-CONTROL: max-age=" + strconv.Itoa(ssdpMaxAgeSeconds),
		"DATE: " + time.Now().UTC().Format(http.TimeFormat),
		"EXT:",
		"LOCATION: " + location,
		"SERVER: " + ssdpServerHeader(),
		"ST: " + target.ST,
		"USN: " + ssdpUSN(target.UUID, target.ST),
		"BOOTID.UPNP.ORG: " + strconv.Itoa(ssdpBootID),
		"CONFIGID.UPNP.ORG: " + strconv.Itoa(ssdpConfigID),
	}
	lines = append(lines, extraHeaders...)
	lines = append(lines, "", "")
	return strings.Join(lines, "\r\n")
}

func ssdpResponseLocations(responses []string) []string {
	seen := map[string]bool{}
	locations := make([]string, 0, len(responses))
	for _, response := range responses {
		location := strings.TrimSpace(ssdpHeader(response, "LOCATION"))
		if location == "" || seen[location] {
			continue
		}
		seen[location] = true
		locations = append(locations, location)
	}
	return locations
}

func ssdpAdvertiseTargets(dlnaUUID, dialUUID string) []ssdpAdvertiseTarget {
	if strings.TrimSpace(dialUUID) == "" {
		dialUUID = dlnaUUID
	}
	return []ssdpAdvertiseTarget{
		{ST: "upnp:rootdevice", UUID: dlnaUUID, Description: "dlna"},
		{ST: "uuid:" + dlnaUUID, UUID: dlnaUUID, Description: "dlna"},
		{ST: dlnaMediaRendererDeviceTypeV1, UUID: dlnaUUID, Description: "dlna"},
		{ST: dlnaMediaRendererDeviceType, UUID: dlnaUUID, Description: "dlna"},
		{ST: "urn:schemas-upnp-org:service:AVTransport:1", UUID: dlnaUUID, Description: "dlna"},
		{ST: dlnaAVTransportServiceType, UUID: dlnaUUID, Description: "dlna"},
		{ST: "urn:schemas-upnp-org:service:RenderingControl:1", UUID: dlnaUUID, Description: "dlna"},
		{ST: dlnaRenderingControlServiceType, UUID: dlnaUUID, Description: "dlna"},
		{ST: "urn:schemas-upnp-org:service:ConnectionManager:1", UUID: dlnaUUID, Description: "dlna"},
		{ST: dlnaConnectionManagerType, UUID: dlnaUUID, Description: "dlna"},
		{ST: msMediaReceiverRegistrarType, UUID: dlnaUUID, Description: "dlna"},
		{ST: dialServiceType, UUID: dialUUID, Description: "dial"},
	}
}

func ssdpAliveMessages(dlnaUUID, dialUUID, primaryURL string) []string {
	targets := ssdpAdvertiseTargets(dlnaUUID, dialUUID)
	messages := make([]string, 0, len(targets))
	for _, target := range targets {
		location, extraHeaders := ssdpLocationAndExtraHeaders(primaryURL, target.Description)
		lines := []string{
			"NOTIFY * HTTP/1.1",
			"HOST: " + ssdpAddress,
			"CACHE-CONTROL: max-age=" + strconv.Itoa(ssdpMaxAgeSeconds),
			"LOCATION: " + location,
			"NT: " + target.ST,
			"NTS: ssdp:alive",
			"SERVER: " + ssdpServerHeader(),
			"USN: " + ssdpUSN(target.UUID, target.ST),
			"BOOTID.UPNP.ORG: " + strconv.Itoa(ssdpBootID),
			"CONFIGID.UPNP.ORG: " + strconv.Itoa(ssdpConfigID),
		}
		lines = append(lines, extraHeaders...)
		lines = append(lines, "", "")
		messages = append(messages, strings.Join(lines, "\r\n"))
	}
	return messages
}

func ssdpByebyeMessages(dlnaUUID, dialUUID string) []string {
	targets := ssdpAdvertiseTargets(dlnaUUID, dialUUID)
	messages := make([]string, 0, len(targets))
	for _, target := range targets {
		lines := []string{
			"NOTIFY * HTTP/1.1",
			"HOST: " + ssdpAddress,
			"NT: " + target.ST,
			"NTS: ssdp:byebye",
			"USN: " + ssdpUSN(target.UUID, target.ST),
			"BOOTID.UPNP.ORG: " + strconv.Itoa(ssdpBootID),
			"CONFIGID.UPNP.ORG: " + strconv.Itoa(ssdpConfigID),
			"",
			"",
		}
		messages = append(messages, strings.Join(lines, "\r\n"))
	}
	return messages
}

func ssdpLocationAndExtraHeaders(primaryURL, description string) (string, []string) {
	if description == "dial" {
		return primaryURL + "/dial/description.xml", []string{"Application-URL: " + primaryURL + "/dial/apps/"}
	}
	return primaryURL + "/dlna/description.xml", []string{"X_DLNADOC: " + dlnaDeviceClass}
}

func ssdpUSN(uuid, target string) string {
	if strings.HasPrefix(strings.ToLower(strings.TrimSpace(target)), "uuid:") {
		return "uuid:" + uuid
	}
	return "uuid:" + uuid + "::" + target
}

func ssdpServerHeader() string {
	osName := runtime.GOOS
	if runtime.GOOS == "windows" {
		osName = "Windows"
	}
	return osName + "/1.0 UPnP/1.0 CAATV/0.1"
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
	_, ok := ssdpSearchResponseTarget(st)
	return ok
}

func ssdpSpecificResponseTarget(dlnaUUID, dialUUID, st string) (ssdpAdvertiseTarget, bool) {
	value := strings.ToLower(strings.TrimSpace(st))
	if value == "" || value == "ssdp:all" {
		return ssdpAdvertiseTarget{}, false
	}
	if value == "upnp:rootdevice" {
		return ssdpAdvertiseTarget{ST: "upnp:rootdevice", UUID: dlnaUUID, Description: "dlna"}, true
	}
	if strings.HasPrefix(value, "uuid:") {
		switch {
		case strings.EqualFold(value, "uuid:"+dlnaUUID):
			return ssdpAdvertiseTarget{ST: "uuid:" + dlnaUUID, UUID: dlnaUUID, Description: "dlna"}, true
		case strings.EqualFold(value, "uuid:"+dialUUID):
			return ssdpAdvertiseTarget{ST: "uuid:" + dialUUID, UUID: dialUUID, Description: "dial"}, true
		default:
			return ssdpAdvertiseTarget{}, false
		}
	}
	target, ok := ssdpSearchResponseTarget(st)
	if !ok {
		return ssdpAdvertiseTarget{}, false
	}
	description := ssdpDescriptionForTarget(target)
	uuid := dlnaUUID
	if description == "dial" {
		uuid = dialUUID
	}
	return ssdpAdvertiseTarget{ST: target, UUID: uuid, Description: description}, true
}

func ssdpSearchResponseTarget(st string) (string, bool) {
	value := strings.ToLower(strings.TrimSpace(st))
	if value == "" || value == "ssdp:all" {
		return "ssdp:all", true
	}
	if value == "upnp:rootdevice" {
		return "upnp:rootdevice", true
	}
	if strings.HasPrefix(value, "uuid:") {
		return strings.TrimSpace(st), true
	}
	if target, ok := ssdpUPnPResponseTarget(value); ok {
		return target, true
	}
	if isMSMediaReceiverRegistrarSSDPType(value) {
		return msMediaReceiverRegistrarType, true
	}
	if isDIALSSDPType(value) {
		return dialServiceType, true
	}
	return "", false
}

func ssdpDescriptionForTarget(st string) string {
	if isDIALSSDPType(st) {
		return "dial"
	}
	return "dlna"
}

func ssdpUPnPResponseTarget(value string) (string, bool) {
	kind, name, version, ok := parseUPnPTarget(value)
	if !ok || version < 1 {
		return "", false
	}
	switch {
	case kind == "device" && name == "mediarenderer":
		if version > 2 {
			return "", false
		}
		return fmt.Sprintf("urn:schemas-upnp-org:device:MediaRenderer:%d", version), true
	case kind == "service" && name == "avtransport":
		if version > 2 {
			return "", false
		}
		return fmt.Sprintf("urn:schemas-upnp-org:service:AVTransport:%d", version), true
	case kind == "service" && name == "renderingcontrol":
		if version > 2 {
			return "", false
		}
		return fmt.Sprintf("urn:schemas-upnp-org:service:RenderingControl:%d", version), true
	case kind == "service" && name == "connectionmanager":
		if version > 2 {
			return "", false
		}
		return fmt.Sprintf("urn:schemas-upnp-org:service:ConnectionManager:%d", version), true
	default:
		return "", false
	}
}

func parseUPnPTarget(value string) (string, string, int, bool) {
	parts := strings.Split(strings.ToLower(strings.TrimSpace(value)), ":")
	if len(parts) != 5 || parts[0] != "urn" || parts[1] != "schemas-upnp-org" {
		return "", "", 0, false
	}
	version, err := strconv.Atoi(parts[4])
	if err != nil {
		return "", "", 0, false
	}
	return parts[2], parts[3], version, true
}

func isDIALSSDPType(st string) bool {
	return strings.EqualFold(strings.TrimSpace(st), dialServiceType)
}

func isMSMediaReceiverRegistrarSSDPType(st string) bool {
	return strings.EqualFold(strings.TrimSpace(st), msMediaReceiverRegistrarType)
}

func (a *App) baseURLForRequest(r *http.Request) string {
	if r == nil {
		return a.primaryURL
	}
	if host := strings.TrimSpace(r.Host); host != "" {
		for _, candidate := range a.urls {
			parsed, err := url.Parse(strings.TrimSpace(candidate))
			if err != nil {
				continue
			}
			if strings.EqualFold(parsed.Host, host) {
				return strings.TrimRight(strings.TrimSpace(candidate), "/")
			}
		}
		if isSafeRequestHost(host) {
			return "http://" + host
		}
	}
	if host, _, err := net.SplitHostPort(strings.TrimSpace(r.RemoteAddr)); err == nil {
		if ip := net.ParseIP(host); ip != nil {
			return ssdpURLForRemoteAddr(a.primaryURL, a.urls, &net.UDPAddr{IP: ip})
		}
	}
	return a.primaryURL
}

func isSafeRequestHost(host string) bool {
	if host == "" || strings.ContainsAny(host, "/\\ \t\r\n") {
		return false
	}
	parsed, err := url.Parse("http://" + host)
	if err != nil || parsed.Host != host {
		return false
	}
	hostname := parsed.Hostname()
	if hostname == "" {
		return false
	}
	if strings.EqualFold(hostname, "localhost") {
		return true
	}
	return net.ParseIP(hostname) != nil
}

func writeStringResponse(w http.ResponseWriter, contentType, body string) {
	w.Header().Set("Content-Type", contentType)
	w.Header().Set("Content-Length", strconv.Itoa(len(body)))
	_, _ = io.WriteString(w, body)
}

func (a *App) handleDLNADescription(w http.ResponseWriter, r *http.Request) {
	a.rememberDLNAHTTPRequest(r, "description")
	baseURL := a.baseURLForRequest(r)
	body := fmt.Sprintf(`<?xml version="1.0" encoding="utf-8"?>
<root xmlns="urn:schemas-upnp-org:device-1-0" xmlns:dlna="urn:schemas-dlna-org:device-1-0">
  <specVersion><major>1</major><minor>0</minor></specVersion>
  <URLBase>%[1]s/</URLBase>
  <device>
    <deviceType>%[6]s</deviceType>
    <friendlyName>%[2]s</friendlyName>
    <manufacturer>CAATV</manufacturer>
    <manufacturerURL>%[1]s/</manufacturerURL>
    <modelDescription>CAATV DLNA Digital Media Renderer</modelDescription>
    <modelName>CAATV Cast Receiver</modelName>
    <modelNumber>0.1</modelNumber>
    <modelURL>%[1]s/</modelURL>
    <serialNumber>%[3]s</serialNumber>
    <UDN>uuid:%[4]s</UDN>
    <dlna:X_DLNADOC>%[5]s</dlna:X_DLNADOC>
    <dlna:X_DLNACAP></dlna:X_DLNACAP>
    <presentationURL>/cast</presentationURL>
    <iconList>
      <icon>
        <mimetype>image/png</mimetype>
        <width>48</width>
        <height>48</height>
        <depth>32</depth>
        <url>/dlna/icon.png</url>
      </icon>
      <icon>
        <mimetype>image/png</mimetype>
        <width>120</width>
        <height>120</height>
        <depth>32</depth>
        <url>/dlna/icon-120.png</url>
      </icon>
    </iconList>
    <serviceList>
      <service>
        <serviceType>urn:schemas-upnp-org:service:AVTransport:1</serviceType>
        <serviceId>urn:upnp-org:serviceId:AVTransport</serviceId>
        <SCPDURL>/dlna/avtransport.xml</SCPDURL>
        <controlURL>/dlna/control/avtransport</controlURL>
        <eventSubURL>/dlna/event/avtransport</eventSubURL>
      </service>
      <service>
        <serviceType>%[7]s</serviceType>
        <serviceId>urn:upnp-org:serviceId:AVTransport2</serviceId>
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
      <service>
        <serviceType>%[8]s</serviceType>
        <serviceId>urn:upnp-org:serviceId:RenderingControl2</serviceId>
        <SCPDURL>/dlna/renderingcontrol.xml</SCPDURL>
        <controlURL>/dlna/control/renderingcontrol</controlURL>
        <eventSubURL>/dlna/event/renderingcontrol</eventSubURL>
      </service>
      <service>
        <serviceType>urn:schemas-upnp-org:service:ConnectionManager:1</serviceType>
        <serviceId>urn:upnp-org:serviceId:ConnectionManager</serviceId>
        <SCPDURL>/dlna/connectionmanager.xml</SCPDURL>
        <controlURL>/dlna/control/connectionmanager</controlURL>
        <eventSubURL>/dlna/event/connectionmanager</eventSubURL>
      </service>
      <service>
        <serviceType>%[9]s</serviceType>
        <serviceId>urn:upnp-org:serviceId:ConnectionManager2</serviceId>
        <SCPDURL>/dlna/connectionmanager.xml</SCPDURL>
        <controlURL>/dlna/control/connectionmanager</controlURL>
        <eventSubURL>/dlna/event/connectionmanager</eventSubURL>
      </service>
      <service>
        <serviceType>urn:microsoft.com:service:X_MS_MediaReceiverRegistrar:1</serviceType>
        <serviceId>urn:microsoft.com:serviceId:X_MS_MediaReceiverRegistrar</serviceId>
        <SCPDURL>/dlna/x-ms-mediareceiverregistrar.xml</SCPDURL>
        <controlURL>/dlna/control/x-ms-mediareceiverregistrar</controlURL>
        <eventSubURL>/dlna/event/x-ms-mediareceiverregistrar</eventSubURL>
      </service>
    </serviceList>
  </device>
</root>`, xmlText(baseURL), xmlText(a.deviceName+" Cast"), xmlText(strings.ReplaceAll(a.dlnaUUID, "-", "")), xmlText(a.dlnaUUID), xmlText(dlnaDeviceClass), xmlText(dlnaMediaRendererDeviceType), xmlText(dlnaAVTransportServiceType), xmlText(dlnaRenderingControlServiceType), xmlText(dlnaConnectionManagerType))
	writeStringResponse(w, "text/xml; charset=utf-8", body)
}

func (a *App) handleDLNAIcon(w http.ResponseWriter, r *http.Request) {
	a.rememberDLNAHTTPRequest(r, "icon")
	if r.Method != http.MethodGet && r.Method != http.MethodHead {
		http.Error(w, "method not allowed", http.StatusMethodNotAllowed)
		return
	}
	body := dlnaIconPNG
	if strings.HasSuffix(r.URL.Path, "/icon-120.png") {
		body = dlnaIcon120PNG
	}
	w.Header().Set("Content-Type", "image/png")
	w.Header().Set("Cache-Control", "public, max-age=86400")
	w.Header().Set("Content-Length", strconv.Itoa(len(body)))
	if r.Method == http.MethodHead {
		return
	}
	_, _ = w.Write(body)
}

func renderDLNAIconPNG(size int) []byte {
	if size < 16 {
		size = 16
	}
	img := image.NewRGBA(image.Rect(0, 0, size, size))
	background := color.RGBA{R: 15, G: 23, B: 42, A: 255}
	accent := color.RGBA{R: 20, G: 184, B: 166, A: 255}
	highlight := color.RGBA{R: 226, G: 232, B: 240, A: 255}
	for y := 0; y < size; y++ {
		for x := 0; x < size; x++ {
			img.SetRGBA(x, y, background)
		}
	}
	margin := size / 6
	screenTop := size / 4
	screenBottom := size * 2 / 3
	for y := screenTop; y < screenBottom; y++ {
		for x := margin; x < size-margin; x++ {
			img.SetRGBA(x, y, accent)
		}
	}
	border := max(2, size/24)
	for y := screenTop; y < screenTop+border; y++ {
		for x := margin; x < size-margin; x++ {
			img.SetRGBA(x, y, highlight)
		}
	}
	for y := screenBottom - border; y < screenBottom; y++ {
		for x := margin; x < size-margin; x++ {
			img.SetRGBA(x, y, highlight)
		}
	}
	for y := screenTop; y < screenBottom; y++ {
		for x := margin; x < margin+border; x++ {
			img.SetRGBA(x, y, highlight)
		}
		for x := size - margin - border; x < size-margin; x++ {
			img.SetRGBA(x, y, highlight)
		}
	}
	standTop := screenBottom
	standBottom := min(size-margin, standTop+size/8)
	standLeft := size/2 - border
	standRight := size/2 + border
	for y := standTop; y < standBottom; y++ {
		for x := standLeft; x < standRight; x++ {
			img.SetRGBA(x, y, highlight)
		}
	}
	baseTop := standBottom
	baseBottom := min(size-margin/2, baseTop+border)
	for y := baseTop; y < baseBottom; y++ {
		for x := size / 3; x < size*2/3; x++ {
			img.SetRGBA(x, y, highlight)
		}
	}
	var buf bytes.Buffer
	if err := png.Encode(&buf, img); err != nil {
		return dlnaIconPNG
	}
	return buf.Bytes()
}

func (a *App) handleDLNAAVTransportSCPD(w http.ResponseWriter, r *http.Request) {
	a.rememberDLNAHTTPRequest(r, "AVTransport SCPD")
	writeStringResponse(w, "text/xml; charset=utf-8", avTransportSCPD)
}

func (a *App) handleDLNARenderingControlSCPD(w http.ResponseWriter, r *http.Request) {
	a.rememberDLNAHTTPRequest(r, "RenderingControl SCPD")
	writeStringResponse(w, "text/xml; charset=utf-8", renderingControlSCPD)
}

func (a *App) handleDLNAConnectionManagerSCPD(w http.ResponseWriter, r *http.Request) {
	a.rememberDLNAHTTPRequest(r, "ConnectionManager SCPD")
	writeStringResponse(w, "text/xml; charset=utf-8", connectionManagerSCPD)
}

func (a *App) handleDLNAMediaReceiverRegistrarSCPD(w http.ResponseWriter, r *http.Request) {
	a.rememberDLNAHTTPRequest(r, "X_MS_MediaReceiverRegistrar SCPD")
	writeStringResponse(w, "text/xml; charset=utf-8", mediaReceiverRegistrarSCPD)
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
	responseNamespace := soapResponseNamespace("AVTransport", r.Header.Get("SOAPAction"))
	respond := func(payload string) {
		writeSOAPResponseNamespace(w, responseNamespace, action, payload)
	}
	a.rememberDLNAHTTPRequest(r, firstNonEmpty(action, "AVTransport SOAP"))

	switch action {
	case "SetAVTransportURI":
		currentURI := xmlLocalValue(body, "CurrentURI")
		title := dlnaTitleFromSOAPMetadata(body, "CurrentURIMetaData")
		if currentURI == "" {
			writeSOAPFault(w, "CurrentURI 不能为空")
			return
		}
		if _, err := a.startCast(r.Context(), castStartRequest{URL: currentURI, Title: title, Source: "DLNA"}, "DLNA"); err != nil {
			writeSOAPFault(w, err.Error())
			return
		}
		respond("")
	case "SetNextAVTransportURI":
		nextURI := xmlLocalValue(body, "NextURI")
		title := dlnaTitleFromSOAPMetadata(body, "NextURIMetaData")
		if nextURI == "" {
			writeSOAPFault(w, "NextURI 不能为空")
			return
		}
		if _, err := a.queueCast(castStartRequest{URL: nextURI, Title: title, Source: "DLNA"}, "DLNA"); err != nil {
			writeSOAPFault(w, err.Error())
			return
		}
		respond("")
	case "Play":
		_, _ = a.controlCast(r.Context(), castControlRequest{Action: "resume"})
		respond("")
	case "Pause":
		_, _ = a.controlCast(r.Context(), castControlRequest{Action: "pause"})
		respond("")
	case "Stop":
		a.stopCast("DLNA")
		respond("")
	case "Next":
		if _, err := a.playQueuedCast(r.Context(), "", "DLNA"); err != nil {
			writeSOAPFault(w, err.Error())
			return
		}
		a.notifyDLNAEventSubscribers("AVTransport")
		respond("")
	case "Previous":
		if _, err := a.previousCast(r.Context(), "DLNA"); err != nil {
			writeSOAPFault(w, err.Error())
			return
		}
		respond("")
	case "Seek":
		unit := xmlLocalValue(body, "Unit")
		target := xmlLocalValue(body, "Target")
		if target != "" {
			seconds, err := parseDLNASeekTarget(unit, target)
			if err != nil {
				writeSOAPFault(w, err.Error())
				return
			}
			_, _ = a.controlCast(r.Context(), castControlRequest{Action: "seek", Value: seconds})
			a.logEvent("DLNA 进度跳转请求：%s", target)
		}
		respond("")
	case "GetTransportInfo":
		status := dlnaTransportState(a.currentCastStatus())
		respond("<CurrentTransportState>" + status + "</CurrentTransportState><CurrentTransportStatus>OK</CurrentTransportStatus><CurrentSpeed>1</CurrentSpeed>")
	case "GetPositionInfo":
		status := a.currentCastStatus()
		duration := formatDLNATime(status.DurationSeconds)
		position := formatDLNATime(status.PositionSeconds)
		metadata := dlnaMediaMetadata(status.Title, status.URL)
		payload := "<Track>1</Track><TrackDuration>" + duration + "</TrackDuration><TrackMetaData>" + xmlText(metadata) + "</TrackMetaData><TrackURI>" + xmlText(status.URL) + "</TrackURI><RelTime>" + position + "</RelTime><AbsTime>" + position + "</AbsTime><RelCount>0</RelCount><AbsCount>0</AbsCount>"
		respond(payload)
	case "GetMediaInfo":
		respond(a.dlnaMediaInfoPayload(a.currentCastStatus()))
	case "GetTransportSettings":
		respond("<PlayMode>NORMAL</PlayMode><RecQualityMode>NOT_IMPLEMENTED</RecQualityMode>")
	case "GetDeviceCapabilities":
		respond("<PlayMedia>NETWORK</PlayMedia><RecMedia>NOT_IMPLEMENTED</RecMedia><RecQualityModes>NOT_IMPLEMENTED</RecQualityModes>")
	case "SetPlayMode":
		mode := strings.ToUpper(strings.TrimSpace(xmlLocalValue(body, "NewPlayMode")))
		if mode != "" && mode != "NORMAL" {
			writeSOAPFault(w, "仅支持 NORMAL 播放模式")
			return
		}
		respond("")
	case "GetCurrentTransportActions":
		respond("<Actions>" + xmlText(a.dlnaCurrentTransportActions(a.currentCastStatus())) + "</Actions>")
	default:
		respond("")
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
	responseNamespace := soapResponseNamespace("RenderingControl", r.Header.Get("SOAPAction"))
	respond := func(payload string) {
		writeSOAPResponseNamespace(w, responseNamespace, action, payload)
	}
	a.rememberDLNAHTTPRequest(r, firstNonEmpty(action, "RenderingControl SOAP"))
	switch action {
	case "ListPresets":
		respond("<CurrentPresetNameList>FactoryDefaults</CurrentPresetNameList>")
	case "SelectPreset":
		respond("")
	case "GetVolume":
		volume, _ := a.currentRenderingControlState()
		respond("<CurrentVolume>" + strconv.Itoa(volume) + "</CurrentVolume>")
	case "SetVolume":
		desired, err := parseDLNAVolume(xmlLocalValue(body, "DesiredVolume"))
		if err != nil {
			writeSOAPFault(w, err.Error())
			return
		}
		a.applyDLNAVolume(r.Context(), desired)
		a.logEvent("DLNA 音量设置请求：%d", desired)
		a.notifyDLNAEventSubscribers("RenderingControl")
		respond("")
	case "GetMute":
		_, muted := a.currentRenderingControlState()
		respond("<CurrentMute>" + boolDLNAInt(muted) + "</CurrentMute>")
	case "SetMute":
		desired, err := parseDLNAMute(xmlLocalValue(body, "DesiredMute"))
		if err != nil {
			writeSOAPFault(w, err.Error())
			return
		}
		a.applyDLNAMute(r.Context(), desired)
		a.notifyDLNAEventSubscribers("RenderingControl")
		respond("")
	default:
		respond("")
	}
}

func (a *App) handleDLNAConnectionManager(w http.ResponseWriter, r *http.Request) {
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
	responseNamespace := soapResponseNamespace("ConnectionManager", r.Header.Get("SOAPAction"))
	respond := func(payload string) {
		writeSOAPResponseNamespace(w, responseNamespace, action, payload)
	}
	a.rememberDLNAHTTPRequest(r, firstNonEmpty(action, "ConnectionManager SOAP"))
	switch action {
	case "GetProtocolInfo":
		respond("<Source></Source><Sink>" + xmlText(dlnaSinkProtocolInfo()) + "</Sink>")
	case "GetCurrentConnectionIDs":
		respond("<ConnectionIDs>0</ConnectionIDs>")
	case "GetCurrentConnectionInfo":
		payload := "<RcsID>0</RcsID><AVTransportID>0</AVTransportID><ProtocolInfo>" + xmlText(dlnaDefaultProtocolInfo()) + "</ProtocolInfo><PeerConnectionManager></PeerConnectionManager><PeerConnectionID>-1</PeerConnectionID><Direction>Input</Direction><Status>OK</Status>"
		respond(payload)
	case "PrepareForConnection":
		payload := "<ConnectionID>0</ConnectionID><AVTransportID>0</AVTransportID><RcsID>0</RcsID>"
		respond(payload)
	case "ConnectionComplete":
		respond("")
	default:
		respond("")
	}
}

func (a *App) handleDLNAMediaReceiverRegistrar(w http.ResponseWriter, r *http.Request) {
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
	a.rememberDLNAHTTPRequest(r, firstNonEmpty(action, "X_MS_MediaReceiverRegistrar SOAP"))
	switch action {
	case "IsAuthorized", "IsValidated":
		writeSOAPResponseNamespace(w, msMediaReceiverRegistrarType, action, "<Result>1</Result>")
	case "RegisterDevice":
		writeSOAPResponseNamespace(w, msMediaReceiverRegistrarType, action, "<RegistrationRespMsg></RegistrationRespMsg>")
	default:
		writeSOAPResponseNamespace(w, msMediaReceiverRegistrarType, action, "")
	}
}

func (a *App) currentRenderingControlState() (int, bool) {
	a.renderingMu.Lock()
	defer a.renderingMu.Unlock()
	volume := clampDLNAVolume(a.renderingVolume)
	if volume != a.renderingVolume {
		a.renderingVolume = volume
	}
	return volume, a.renderingMuted
}

func (a *App) applyDLNAVolume(ctx context.Context, desired int) {
	desired = clampDLNAVolume(desired)
	a.renderingMu.Lock()
	current := clampDLNAVolume(a.renderingVolume)
	a.renderingVolume = desired
	wasMuted := a.renderingMuted
	if desired > 0 {
		a.renderingMuted = false
	}
	a.renderingMu.Unlock()

	if wasMuted && desired > 0 {
		_ = a.executor.MediaCommand(ctx, "mute")
	}
	action := "volume_up"
	delta := desired - current
	if delta < 0 {
		action = "volume_down"
		delta = -delta
	}
	steps := (delta + 4) / 5
	for i := 0; i < steps; i++ {
		_ = a.executor.MediaCommand(ctx, action)
	}
}

func (a *App) applyDLNAMute(ctx context.Context, desired bool) {
	a.renderingMu.Lock()
	changed := a.renderingMuted != desired
	a.renderingMuted = desired
	a.renderingMu.Unlock()
	if changed {
		_ = a.executor.MediaCommand(ctx, "mute")
	}
}

func parseDLNAVolume(value string) (int, error) {
	if strings.TrimSpace(value) == "" {
		return 0, fmt.Errorf("DesiredVolume 不能为空")
	}
	volume, err := strconv.Atoi(strings.TrimSpace(value))
	if err != nil {
		return 0, fmt.Errorf("DesiredVolume 无效：%s", value)
	}
	return clampDLNAVolume(volume), nil
}

func parseDLNAMute(value string) (bool, error) {
	switch strings.ToLower(strings.TrimSpace(value)) {
	case "1", "true", "yes":
		return true, nil
	case "0", "false", "no":
		return false, nil
	default:
		return false, fmt.Errorf("DesiredMute 无效：%s", value)
	}
}

func clampDLNAVolume(value int) int {
	if value < 0 {
		return 0
	}
	if value > 100 {
		return 100
	}
	return value
}

func boolDLNAInt(value bool) string {
	if value {
		return "1"
	}
	return "0"
}

func (a *App) handleDLNAEvent(service string) http.HandlerFunc {
	return func(w http.ResponseWriter, r *http.Request) {
		a.rememberDLNAHTTPRequest(r, service+" "+r.Method)
		if !isLocalNetworkRequest(r) {
			http.Error(w, "forbidden", http.StatusForbidden)
			return
		}
		switch r.Method {
		case "SUBSCRIBE":
			a.handleDLNAEventSubscribe(w, r, service)
		case "UNSUBSCRIBE":
			a.handleDLNAEventUnsubscribe(w, r, service)
		default:
			http.Error(w, "method not allowed", http.StatusMethodNotAllowed)
		}
	}
}

func (a *App) handleDLNAEventSubscribe(w http.ResponseWriter, r *http.Request, service string) {
	now := time.Now()
	timeout := parseDLNAEventTimeout(r.Header.Get("TIMEOUT"))
	sid := strings.TrimSpace(r.Header.Get("SID"))
	a.pruneDLNAEventSubscriptions(now)

	if sid != "" {
		a.dlnaEventMu.Lock()
		sub, ok := a.dlnaEventSubscriptions[sid]
		if ok && sub.Service == service {
			sub.TimeoutSeconds = timeout
			sub.ExpiresAt = now.Add(time.Duration(timeout) * time.Second)
			a.dlnaEventSubscriptions[sid] = sub
		}
		a.dlnaEventMu.Unlock()
		if !ok || sub.Service != service {
			http.Error(w, "subscription not found", http.StatusPreconditionFailed)
			return
		}
		writeDLNAEventSubscribeHeaders(w, sid, timeout)
		w.WriteHeader(http.StatusOK)
		return
	}

	if strings.ToLower(strings.TrimSpace(r.Header.Get("NT"))) != "upnp:event" {
		http.Error(w, "missing NT header", http.StatusPreconditionFailed)
		return
	}
	callbacks := parseDLNACallbackURLs(r.Header.Get("CALLBACK"))
	if len(callbacks) == 0 {
		http.Error(w, "missing CALLBACK header", http.StatusPreconditionFailed)
		return
	}
	subscription := dlnaEventSubscription{
		SID:            newDLNAEventSID(),
		Service:        service,
		Callbacks:      callbacks,
		TimeoutSeconds: timeout,
		ExpiresAt:      now.Add(time.Duration(timeout) * time.Second),
		Seq:            0,
	}
	a.dlnaEventMu.Lock()
	if a.dlnaEventSubscriptions == nil {
		a.dlnaEventSubscriptions = map[string]dlnaEventSubscription{}
	}
	a.dlnaEventSubscriptions[subscription.SID] = subscription
	a.dlnaEventMu.Unlock()

	writeDLNAEventSubscribeHeaders(w, subscription.SID, timeout)
	w.WriteHeader(http.StatusOK)
	a.logEvent("DLNA 事件订阅：%s", service)
	go a.notifyDLNAEventSubscription(subscription)
}

func (a *App) handleDLNAEventUnsubscribe(w http.ResponseWriter, r *http.Request, service string) {
	sid := strings.TrimSpace(r.Header.Get("SID"))
	if sid == "" {
		http.Error(w, "missing SID header", http.StatusPreconditionFailed)
		return
	}
	a.pruneDLNAEventSubscriptions(time.Now())
	a.dlnaEventMu.Lock()
	sub, ok := a.dlnaEventSubscriptions[sid]
	if ok && sub.Service == service {
		delete(a.dlnaEventSubscriptions, sid)
	}
	a.dlnaEventMu.Unlock()
	if !ok || sub.Service != service {
		http.Error(w, "subscription not found", http.StatusPreconditionFailed)
		return
	}
	w.WriteHeader(http.StatusOK)
	a.logEvent("DLNA 事件取消订阅：%s", service)
}

func (a *App) pruneDLNAEventSubscriptions(now time.Time) {
	a.dlnaEventMu.Lock()
	defer a.dlnaEventMu.Unlock()
	for sid, sub := range a.dlnaEventSubscriptions {
		if !sub.ExpiresAt.IsZero() && now.After(sub.ExpiresAt) {
			delete(a.dlnaEventSubscriptions, sid)
		}
	}
}

func (a *App) notifyDLNAEventSubscribers(service string) {
	subscribers := a.dlnaEventSubscribers(service, time.Now())
	for _, sub := range subscribers {
		go a.notifyDLNAEventSubscription(sub)
	}
}

func (a *App) dlnaEventSubscribers(service string, now time.Time) []dlnaEventSubscription {
	a.dlnaEventMu.Lock()
	defer a.dlnaEventMu.Unlock()
	subscribers := []dlnaEventSubscription{}
	for sid, sub := range a.dlnaEventSubscriptions {
		if !sub.ExpiresAt.IsZero() && now.After(sub.ExpiresAt) {
			delete(a.dlnaEventSubscriptions, sid)
			continue
		}
		if sub.Service != service {
			continue
		}
		sub.Seq++
		a.dlnaEventSubscriptions[sid] = sub
		subscribers = append(subscribers, sub)
	}
	return subscribers
}

func (a *App) notifyDLNAEventSubscription(sub dlnaEventSubscription) {
	volume, muted := a.currentRenderingControlState()
	body := dlnaEventPropertySet(sub.Service, a.currentCastStatus(), volume, muted)
	client := http.Client{Timeout: 2 * time.Second}
	for _, callback := range sub.Callbacks {
		req, err := http.NewRequest("NOTIFY", callback, strings.NewReader(body))
		if err != nil {
			continue
		}
		req.Header.Set("Content-Type", `text/xml; charset="utf-8"`)
		req.Header.Set("NT", "upnp:event")
		req.Header.Set("NTS", "upnp:propchange")
		req.Header.Set("SID", sub.SID)
		req.Header.Set("SEQ", strconv.FormatUint(uint64(sub.Seq), 10))
		resp, err := client.Do(req)
		if err != nil {
			a.logger.Printf("dlna event notify failed: %s: %v", callback, err)
			continue
		}
		_, _ = io.Copy(io.Discard, resp.Body)
		_ = resp.Body.Close()
	}
}

func writeDLNAEventSubscribeHeaders(w http.ResponseWriter, sid string, timeout int) {
	w.Header().Set("SID", sid)
	w.Header().Set("TIMEOUT", fmt.Sprintf("Second-%d", timeout))
	w.Header().Set("Content-Length", "0")
}

func parseDLNAEventTimeout(value string) int {
	normalized := strings.ToLower(strings.TrimSpace(value))
	if normalized == "" || normalized == "infinite" {
		return defaultDLNAEventTimeoutSeconds
	}
	normalized = strings.TrimPrefix(normalized, "second-")
	seconds, err := strconv.Atoi(normalized)
	if err != nil {
		return defaultDLNAEventTimeoutSeconds
	}
	if seconds < 60 {
		return 60
	}
	if seconds > 7200 {
		return 7200
	}
	return seconds
}

func parseDLNACallbackURLs(value string) []string {
	raw := strings.TrimSpace(value)
	if raw == "" {
		return nil
	}
	urls := []string{}
	for {
		start := strings.Index(raw, "<")
		end := strings.Index(raw, ">")
		if start < 0 || end <= start {
			break
		}
		if callback := normalizeDLNACallbackURL(raw[start+1 : end]); callback != "" {
			urls = append(urls, callback)
		}
		raw = raw[end+1:]
	}
	if len(urls) > 0 {
		return urls
	}
	for _, field := range strings.Fields(raw) {
		if callback := normalizeDLNACallbackURL(strings.Trim(field, "<>")); callback != "" {
			urls = append(urls, callback)
		}
	}
	return urls
}

func normalizeDLNACallbackURL(value string) string {
	parsed, err := url.Parse(strings.TrimSpace(value))
	if err != nil || parsed.Scheme == "" || parsed.Host == "" {
		return ""
	}
	if parsed.Scheme != "http" && parsed.Scheme != "https" {
		return ""
	}
	return parsed.String()
}

func newDLNAEventSID() string {
	buffer := make([]byte, 16)
	if _, err := rand.Read(buffer); err != nil {
		sum := sha1.Sum([]byte(fmt.Sprintf("dlna-event|%d", time.Now().UnixNano())))
		buffer = sum[:16]
	}
	return fmt.Sprintf("uuid:%s-%s-%s-%s-%s",
		hex.EncodeToString(buffer[0:4]),
		hex.EncodeToString(buffer[4:6]),
		hex.EncodeToString(buffer[6:8]),
		hex.EncodeToString(buffer[8:10]),
		hex.EncodeToString(buffer[10:16]),
	)
}

func dlnaEventPropertySet(service string, status CastStatus, volume int, muted bool) string {
	var namespace string
	var inner string
	switch service {
	case "RenderingControl":
		namespace = "urn:schemas-upnp-org:metadata-1-0/RCS/"
		inner = `<Event xmlns="` + namespace + `"><InstanceID val="0"><Volume channel="Master" val="` + strconv.Itoa(clampDLNAVolume(volume)) + `"/><Mute channel="Master" val="` + boolDLNAInt(muted) + `"/></InstanceID></Event>`
	case "ConnectionManager":
		return `<?xml version="1.0" encoding="utf-8"?>` +
			`<e:propertyset xmlns:e="urn:schemas-upnp-org:event-1-0">` +
			`<e:property><SinkProtocolInfo>` + xmlText(dlnaSinkProtocolInfo()) + `</SinkProtocolInfo></e:property>` +
			`<e:property><SourceProtocolInfo></SourceProtocolInfo></e:property>` +
			`<e:property><CurrentConnectionIDs>0</CurrentConnectionIDs></e:property>` +
			`</e:propertyset>`
	case msMediaReceiverRegistrarName:
		return `<?xml version="1.0" encoding="utf-8"?>` +
			`<e:propertyset xmlns:e="urn:schemas-upnp-org:event-1-0">` +
			`<e:property><AuthorizationGrantedUpdateID>0</AuthorizationGrantedUpdateID></e:property>` +
			`<e:property><AuthorizationDeniedUpdateID>0</AuthorizationDeniedUpdateID></e:property>` +
			`<e:property><ValidationSucceededUpdateID>0</ValidationSucceededUpdateID></e:property>` +
			`<e:property><ValidationRevokedUpdateID>0</ValidationRevokedUpdateID></e:property>` +
			`</e:propertyset>`
	default:
		namespace = "urn:schemas-upnp-org:metadata-1-0/AVT/"
		inner = `<Event xmlns="` + namespace + `"><InstanceID val="0"><TransportState val="` + xmlText(dlnaTransportState(status)) + `"/><CurrentTrackURI val="` + xmlText(status.URL) + `"/></InstanceID></Event>`
	}
	return `<?xml version="1.0" encoding="utf-8"?>` +
		`<e:propertyset xmlns:e="urn:schemas-upnp-org:event-1-0">` +
		`<e:property><LastChange>` + xmlText(inner) + `</LastChange></e:property>` +
		`</e:propertyset>`
}

func soapActionName(header string) string {
	_, action := soapActionParts(header)
	return action
}

func soapActionNamespace(header string) string {
	namespace, _ := soapActionParts(header)
	return namespace
}

func soapActionParts(header string) (string, string) {
	value := strings.Trim(strings.TrimSpace(header), `"`)
	if idx := strings.LastIndex(value, "#"); idx >= 0 && idx < len(value)-1 {
		return strings.TrimSpace(value[:idx]), strings.TrimSpace(value[idx+1:])
	}
	return "", ""
}

func soapResponseNamespace(service, soapActionHeader string) string {
	namespace := soapActionNamespace(soapActionHeader)
	prefix := "urn:schemas-upnp-org:service:" + service + ":"
	if strings.HasPrefix(strings.ToLower(namespace), strings.ToLower(prefix)) {
		return namespace
	}
	return prefix + "2"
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
	metadata = strings.TrimSpace(metadata)
	if metadata == "" {
		return ""
	}
	title := xmlLocalValue([]byte(metadata), "title")
	if title != "" {
		return title
	}
	if !strings.Contains(metadata, "<") && len([]rune(metadata)) <= 160 {
		return metadata
	}
	return ""
}

func dlnaTitleFromSOAPMetadata(body []byte, metadataLocal string) string {
	if title := dlnaTitleFromMetadata(xmlLocalValue(body, metadataLocal)); title != "" {
		return title
	}
	decoder := xml.NewDecoder(bytes.NewReader(body))
	inMetadata := false
	depth := 0
	for {
		token, err := decoder.Token()
		if err != nil {
			return ""
		}
		switch typed := token.(type) {
		case xml.StartElement:
			if !inMetadata && typed.Name.Local == metadataLocal {
				inMetadata = true
				depth = 1
				continue
			}
			if !inMetadata {
				continue
			}
			depth++
			if strings.EqualFold(typed.Name.Local, "title") {
				var value string
				if err := decoder.DecodeElement(&value, &typed); err == nil {
					return strings.Join(strings.Fields(strings.TrimSpace(value)), " ")
				}
				return ""
			}
		case xml.EndElement:
			if inMetadata {
				depth--
				if depth <= 0 {
					return ""
				}
			}
		}
	}
}

func dlnaTransportState(status CastStatus) string {
	if !status.Active {
		return "STOPPED"
	}
	switch strings.ToLower(status.Status) {
	case "paused":
		return "PAUSED_PLAYBACK"
	case "loading":
		return "TRANSITIONING"
	case "stopped", "ended":
		return "STOPPED"
	default:
		return "PLAYING"
	}
}

func (a *App) dlnaMediaInfoPayload(status CastStatus) string {
	duration := formatDLNATime(status.DurationSeconds)
	if !status.Active {
		duration = "00:00:00"
	}
	nextURI, nextMeta := a.dlnaNextMediaInfo()
	metadata := dlnaMediaMetadata(status.Title, status.URL)
	return "<NrTracks>1</NrTracks>" +
		"<MediaDuration>" + duration + "</MediaDuration>" +
		"<CurrentURI>" + xmlText(status.URL) + "</CurrentURI>" +
		"<CurrentURIMetaData>" + xmlText(metadata) + "</CurrentURIMetaData>" +
		"<NextURI>" + xmlText(nextURI) + "</NextURI>" +
		"<NextURIMetaData>" + xmlText(nextMeta) + "</NextURIMetaData>" +
		"<PlayMedium>NETWORK</PlayMedium>" +
		"<RecordMedium>NOT_IMPLEMENTED</RecordMedium>" +
		"<WriteStatus>NOT_IMPLEMENTED</WriteStatus>"
}

func (a *App) dlnaNextMediaInfo() (string, string) {
	a.castMu.RLock()
	defer a.castMu.RUnlock()
	if len(a.castQueue) == 0 {
		return "", ""
	}
	next := a.castQueue[0]
	return next.URL, dlnaMediaMetadata(next.Title, next.URL)
}

func dlnaMediaMetadata(title string, mediaURL string) string {
	mediaURL = strings.TrimSpace(mediaURL)
	if mediaURL == "" {
		return ""
	}
	title = strings.TrimSpace(title)
	if title == "" {
		if _, parsed, err := normalizeCastURL(mediaURL); err == nil {
			title = castTitleFromURL(parsed)
		}
	}
	if title == "" {
		title = "CAATV Cast"
	}
	className := "object.item.videoItem"
	contentType := dlnaMediaContentType(title, mediaURL)
	if strings.HasPrefix(contentType, "audio/") {
		className = "object.item.audioItem.musicTrack"
	}
	return `<DIDL-Lite xmlns:dc="http://purl.org/dc/elements/1.1/" xmlns:upnp="urn:schemas-upnp-org:metadata-1-0/upnp/" xmlns="urn:schemas-upnp-org:metadata-1-0/DIDL-Lite/">` +
		`<item id="0" parentID="0" restricted="1">` +
		`<dc:title>` + xmlText(title) + `</dc:title>` +
		`<upnp:class>` + className + `</upnp:class>` +
		`<res protocolInfo="` + xmlText(dlnaProtocolInfo(contentType)) + `">` + xmlText(mediaURL) + `</res>` +
		`</item></DIDL-Lite>`
}

func dlnaMediaContentType(title string, mediaURL string) string {
	for _, candidate := range []string{mediaURL, title} {
		if candidate == "" {
			continue
		}
		if contentType := dlnaContentTypeByExtension(candidate); contentType != "" {
			return contentType
		}
	}
	return "*"
}

func dlnaContentTypeByExtension(value string) string {
	if _, parsed, err := normalizeCastURL(value); err == nil {
		value = parsed.Path
	}
	ext := strings.ToLower(path.Ext(value))
	switch ext {
	case ".mp4", ".m4v":
		return "video/mp4"
	case ".webm":
		return "video/webm"
	case ".ogv", ".ogg":
		return "video/ogg"
	case ".mov":
		return "video/quicktime"
	case ".m3u8":
		return "application/vnd.apple.mpegurl"
	case ".mpd":
		return "application/dash+xml"
	case ".mp3":
		return "audio/mpeg"
	case ".m4a":
		return "audio/mp4"
	case ".aac":
		return "audio/aac"
	case ".wav":
		return "audio/wav"
	case ".flac":
		return "audio/flac"
	default:
		if contentType := mediaContentTypeByExtension(value); contentType != "" {
			return contentType
		}
		return ""
	}
}

func dlnaProtocolInfo(contentType string) string {
	contentType = strings.TrimSpace(contentType)
	if contentType == "" {
		contentType = "*"
	}
	return "http-get:*:" + contentType + ":*"
}

func (a *App) dlnaCurrentTransportActions(status CastStatus) string {
	if !status.Active {
		return "Play"
	}
	actions := []string{"Stop", "Pause", "Play", "Previous"}
	if status.DurationSeconds > 0 {
		actions = append(actions, "Seek")
	}
	a.castMu.RLock()
	hasNext := len(a.castQueue) > 0
	a.castMu.RUnlock()
	if hasNext {
		actions = append(actions, "Next")
	}
	return strings.Join(actions, ",")
}

func dlnaSinkProtocolInfo() string {
	return strings.Join([]string{
		"http-get:*:video/mp4:*",
		"http-get:*:video/mp4:DLNA.ORG_PN=AVC_MP4_MP_HD_720p_AAC;DLNA.ORG_OP=01;DLNA.ORG_CI=0;DLNA.ORG_FLAGS=01700000000000000000000000000000",
		"http-get:*:video/mp4:DLNA.ORG_PN=AVC_MP4_MP_HD_1080i_AAC;DLNA.ORG_OP=01;DLNA.ORG_CI=0;DLNA.ORG_FLAGS=01700000000000000000000000000000",
		"http-get:*:video/webm:*",
		"http-get:*:video/ogg:*",
		"http-get:*:video/quicktime:*",
		"http-get:*:audio/mpeg:*",
		"http-get:*:audio/mpeg:DLNA.ORG_PN=MP3;DLNA.ORG_OP=01;DLNA.ORG_CI=0;DLNA.ORG_FLAGS=01700000000000000000000000000000",
		"http-get:*:audio/mp4:*",
		"http-get:*:audio/aac:*",
		"http-get:*:audio/aac:DLNA.ORG_PN=AAC_ISO;DLNA.ORG_OP=01;DLNA.ORG_CI=0;DLNA.ORG_FLAGS=01700000000000000000000000000000",
		"http-get:*:audio/wav:*",
		"http-get:*:audio/flac:*",
		"http-get:*:application/vnd.apple.mpegurl:*",
		"http-get:*:application/x-mpegurl:*",
		"http-get:*:application/dash+xml:*",
	}, ",")
}

func dlnaDefaultProtocolInfo() string {
	return "http-get:*:*:*"
}

func parseDLNATimeTarget(target string) (float64, error) {
	value := strings.TrimSpace(target)
	if value == "" {
		return 0, fmt.Errorf("Seek Target 不能为空")
	}
	value = strings.TrimSpace(strings.TrimPrefix(value, "npt="))
	value = strings.TrimSpace(strings.TrimPrefix(value, "NPT="))
	if before, _, ok := strings.Cut(value, "-"); ok {
		value = strings.TrimSpace(before)
	}
	value = strings.TrimSuffix(value, "s")
	value = strings.TrimSuffix(value, "S")
	if seconds, err := strconv.ParseFloat(value, 64); err == nil {
		return clampSeconds(seconds), nil
	}
	parts := strings.Split(value, ":")
	if len(parts) != 3 {
		return 0, fmt.Errorf("不支持的 Seek Target: %s", target)
	}
	hours, err := strconv.Atoi(parts[0])
	if err != nil {
		return 0, fmt.Errorf("不支持的 Seek Target: %s", target)
	}
	minutes, err := strconv.Atoi(parts[1])
	if err != nil || minutes < 0 || minutes > 59 {
		return 0, fmt.Errorf("不支持的 Seek Target: %s", target)
	}
	seconds, err := strconv.ParseFloat(parts[2], 64)
	if err != nil || seconds < 0 || seconds >= 60 {
		return 0, fmt.Errorf("不支持的 Seek Target: %s", target)
	}
	return clampSeconds(float64(hours*3600+minutes*60) + seconds), nil
}

func parseDLNASeekTarget(unit, target string) (float64, error) {
	normalizedUnit := strings.ToUpper(strings.TrimSpace(unit))
	switch normalizedUnit {
	case "", "REL_TIME", "ABS_TIME", "X_DLNA_SEEKTIME", "X_DLNA_SEEK_TIME", "NPT":
		return parseDLNATimeTarget(target)
	default:
		return 0, fmt.Errorf("不支持的 Seek Unit: %s", unit)
	}
}

func formatDLNATime(seconds float64) string {
	total := int(clampSeconds(seconds) + 0.5)
	hours := total / 3600
	minutes := (total % 3600) / 60
	secs := total % 60
	return fmt.Sprintf("%02d:%02d:%02d", hours, minutes, secs)
}

func writeSOAPResponse(w http.ResponseWriter, service, action, payload string) {
	writeSOAPResponseNamespace(w, "urn:schemas-upnp-org:service:"+service+":1", action, payload)
}

func writeSOAPResponseNamespace(w http.ResponseWriter, namespace, action, payload string) {
	w.Header().Set("Content-Type", `text/xml; charset="utf-8"`)
	response := fmt.Sprintf(`<?xml version="1.0" encoding="utf-8"?>
<s:Envelope xmlns:s="http://schemas.xmlsoap.org/soap/envelope/" s:encodingStyle="http://schemas.xmlsoap.org/soap/encoding/">
  <s:Body>
    <u:%sResponse xmlns:u="%s">%s</u:%sResponse>
  </s:Body>
</s:Envelope>`, action, namespace, payload, action)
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

type scpdArgument struct {
	Name                 string
	Direction            string
	RelatedStateVariable string
}

func scpdArg(name, direction, relatedStateVariable string) scpdArgument {
	return scpdArgument{Name: name, Direction: direction, RelatedStateVariable: relatedStateVariable}
}

func scpdArgumentList(args ...scpdArgument) string {
	var builder strings.Builder
	builder.WriteString("<argumentList>")
	for _, arg := range args {
		builder.WriteString("<argument><name>")
		builder.WriteString(arg.Name)
		builder.WriteString("</name><direction>")
		builder.WriteString(arg.Direction)
		builder.WriteString("</direction><relatedStateVariable>")
		builder.WriteString(arg.RelatedStateVariable)
		builder.WriteString("</relatedStateVariable></argument>")
	}
	builder.WriteString("</argumentList>")
	return builder.String()
}

func addSCPDArguments(base string, actionArguments map[string]string) string {
	out := base
	for action, arguments := range actionArguments {
		needle := "<action><name>" + action + "</name></action>"
		replacement := "<action><name>" + action + "</name>" + arguments + "</action>"
		out = strings.ReplaceAll(out, needle, replacement)
	}
	return out
}

var avTransportSCPD = addSCPDArguments(avTransportSCPDBase, map[string]string{
	"SetAVTransportURI": scpdArgumentList(
		scpdArg("InstanceID", "in", "A_ARG_TYPE_InstanceID"),
		scpdArg("CurrentURI", "in", "CurrentURI"),
		scpdArg("CurrentURIMetaData", "in", "CurrentURIMetaData"),
	),
	"SetNextAVTransportURI": scpdArgumentList(
		scpdArg("InstanceID", "in", "A_ARG_TYPE_InstanceID"),
		scpdArg("NextURI", "in", "NextURI"),
		scpdArg("NextURIMetaData", "in", "NextURIMetaData"),
	),
	"Play": scpdArgumentList(
		scpdArg("InstanceID", "in", "A_ARG_TYPE_InstanceID"),
		scpdArg("Speed", "in", "TransportPlaySpeed"),
	),
	"Pause":    scpdArgumentList(scpdArg("InstanceID", "in", "A_ARG_TYPE_InstanceID")),
	"Stop":     scpdArgumentList(scpdArg("InstanceID", "in", "A_ARG_TYPE_InstanceID")),
	"Next":     scpdArgumentList(scpdArg("InstanceID", "in", "A_ARG_TYPE_InstanceID")),
	"Previous": scpdArgumentList(scpdArg("InstanceID", "in", "A_ARG_TYPE_InstanceID")),
	"Seek": scpdArgumentList(
		scpdArg("InstanceID", "in", "A_ARG_TYPE_InstanceID"),
		scpdArg("Unit", "in", "A_ARG_TYPE_SeekMode"),
		scpdArg("Target", "in", "A_ARG_TYPE_SeekTarget"),
	),
	"GetTransportInfo": scpdArgumentList(
		scpdArg("InstanceID", "in", "A_ARG_TYPE_InstanceID"),
		scpdArg("CurrentTransportState", "out", "TransportState"),
		scpdArg("CurrentTransportStatus", "out", "TransportStatus"),
		scpdArg("CurrentSpeed", "out", "TransportPlaySpeed"),
	),
	"GetPositionInfo": scpdArgumentList(
		scpdArg("InstanceID", "in", "A_ARG_TYPE_InstanceID"),
		scpdArg("Track", "out", "A_ARG_TYPE_Uint32"),
		scpdArg("TrackDuration", "out", "CurrentTrackDuration"),
		scpdArg("TrackMetaData", "out", "CurrentTrackMetaData"),
		scpdArg("TrackURI", "out", "CurrentTrackURI"),
		scpdArg("RelTime", "out", "RelativeTimePosition"),
		scpdArg("AbsTime", "out", "AbsoluteTimePosition"),
		scpdArg("RelCount", "out", "RelativeCounterPosition"),
		scpdArg("AbsCount", "out", "AbsoluteCounterPosition"),
	),
	"GetMediaInfo": scpdArgumentList(
		scpdArg("InstanceID", "in", "A_ARG_TYPE_InstanceID"),
		scpdArg("NrTracks", "out", "NumberOfTracks"),
		scpdArg("MediaDuration", "out", "CurrentMediaDuration"),
		scpdArg("CurrentURI", "out", "CurrentURI"),
		scpdArg("CurrentURIMetaData", "out", "CurrentURIMetaData"),
		scpdArg("NextURI", "out", "NextURI"),
		scpdArg("NextURIMetaData", "out", "NextURIMetaData"),
		scpdArg("PlayMedium", "out", "PlaybackStorageMedium"),
		scpdArg("RecordMedium", "out", "RecordStorageMedium"),
		scpdArg("WriteStatus", "out", "RecordMediumWriteStatus"),
	),
	"GetTransportSettings": scpdArgumentList(
		scpdArg("InstanceID", "in", "A_ARG_TYPE_InstanceID"),
		scpdArg("PlayMode", "out", "CurrentPlayMode"),
		scpdArg("RecQualityMode", "out", "CurrentRecordQualityMode"),
	),
	"GetDeviceCapabilities": scpdArgumentList(
		scpdArg("InstanceID", "in", "A_ARG_TYPE_InstanceID"),
		scpdArg("PlayMedia", "out", "PossiblePlaybackStorageMedia"),
		scpdArg("RecMedia", "out", "PossibleRecordStorageMedia"),
		scpdArg("RecQualityModes", "out", "PossibleRecordQualityModes"),
	),
	"SetPlayMode": scpdArgumentList(
		scpdArg("InstanceID", "in", "A_ARG_TYPE_InstanceID"),
		scpdArg("NewPlayMode", "in", "CurrentPlayMode"),
	),
	"GetCurrentTransportActions": scpdArgumentList(
		scpdArg("InstanceID", "in", "A_ARG_TYPE_InstanceID"),
		scpdArg("Actions", "out", "CurrentTransportActions"),
	),
})

var renderingControlSCPD = addSCPDArguments(renderingControlSCPDBase, map[string]string{
	"ListPresets": scpdArgumentList(
		scpdArg("InstanceID", "in", "A_ARG_TYPE_InstanceID"),
		scpdArg("CurrentPresetNameList", "out", "PresetNameList"),
	),
	"SelectPreset": scpdArgumentList(
		scpdArg("InstanceID", "in", "A_ARG_TYPE_InstanceID"),
		scpdArg("PresetName", "in", "A_ARG_TYPE_PresetName"),
	),
	"GetVolume": scpdArgumentList(
		scpdArg("InstanceID", "in", "A_ARG_TYPE_InstanceID"),
		scpdArg("Channel", "in", "A_ARG_TYPE_Channel"),
		scpdArg("CurrentVolume", "out", "Volume"),
	),
	"SetVolume": scpdArgumentList(
		scpdArg("InstanceID", "in", "A_ARG_TYPE_InstanceID"),
		scpdArg("Channel", "in", "A_ARG_TYPE_Channel"),
		scpdArg("DesiredVolume", "in", "Volume"),
	),
	"GetMute": scpdArgumentList(
		scpdArg("InstanceID", "in", "A_ARG_TYPE_InstanceID"),
		scpdArg("Channel", "in", "A_ARG_TYPE_Channel"),
		scpdArg("CurrentMute", "out", "Mute"),
	),
	"SetMute": scpdArgumentList(
		scpdArg("InstanceID", "in", "A_ARG_TYPE_InstanceID"),
		scpdArg("Channel", "in", "A_ARG_TYPE_Channel"),
		scpdArg("DesiredMute", "in", "Mute"),
	),
})

var connectionManagerSCPD = addSCPDArguments(connectionManagerSCPDBase, map[string]string{
	"GetProtocolInfo": scpdArgumentList(
		scpdArg("Source", "out", "SourceProtocolInfo"),
		scpdArg("Sink", "out", "SinkProtocolInfo"),
	),
	"GetCurrentConnectionIDs": scpdArgumentList(
		scpdArg("ConnectionIDs", "out", "CurrentConnectionIDs"),
	),
	"GetCurrentConnectionInfo": scpdArgumentList(
		scpdArg("ConnectionID", "in", "A_ARG_TYPE_ConnectionID"),
		scpdArg("RcsID", "out", "A_ARG_TYPE_RcsID"),
		scpdArg("AVTransportID", "out", "A_ARG_TYPE_AVTransportID"),
		scpdArg("ProtocolInfo", "out", "A_ARG_TYPE_ProtocolInfo"),
		scpdArg("PeerConnectionManager", "out", "A_ARG_TYPE_ConnectionManager"),
		scpdArg("PeerConnectionID", "out", "A_ARG_TYPE_ConnectionID"),
		scpdArg("Direction", "out", "A_ARG_TYPE_Direction"),
		scpdArg("Status", "out", "A_ARG_TYPE_ConnectionStatus"),
	),
	"PrepareForConnection": scpdArgumentList(
		scpdArg("RemoteProtocolInfo", "in", "A_ARG_TYPE_ProtocolInfo"),
		scpdArg("PeerConnectionManager", "in", "A_ARG_TYPE_ConnectionManager"),
		scpdArg("PeerConnectionID", "in", "A_ARG_TYPE_ConnectionID"),
		scpdArg("Direction", "in", "A_ARG_TYPE_Direction"),
		scpdArg("ConnectionID", "out", "A_ARG_TYPE_ConnectionID"),
		scpdArg("AVTransportID", "out", "A_ARG_TYPE_AVTransportID"),
		scpdArg("RcsID", "out", "A_ARG_TYPE_RcsID"),
	),
	"ConnectionComplete": scpdArgumentList(
		scpdArg("ConnectionID", "in", "A_ARG_TYPE_ConnectionID"),
	),
})

const mediaReceiverRegistrarSCPD = `<?xml version="1.0" encoding="utf-8"?>
<scpd xmlns="urn:schemas-upnp-org:service-1-0">
  <specVersion><major>1</major><minor>0</minor></specVersion>
  <actionList>
    <action>
      <name>IsAuthorized</name>
      <argumentList>
        <argument><name>DeviceID</name><direction>in</direction><relatedStateVariable>A_ARG_TYPE_DeviceID</relatedStateVariable></argument>
        <argument><name>Result</name><direction>out</direction><relatedStateVariable>A_ARG_TYPE_Result</relatedStateVariable></argument>
      </argumentList>
    </action>
    <action>
      <name>RegisterDevice</name>
      <argumentList>
        <argument><name>RegistrationReqMsg</name><direction>in</direction><relatedStateVariable>A_ARG_TYPE_RegistrationReqMsg</relatedStateVariable></argument>
        <argument><name>RegistrationRespMsg</name><direction>out</direction><relatedStateVariable>A_ARG_TYPE_RegistrationRespMsg</relatedStateVariable></argument>
      </argumentList>
    </action>
    <action>
      <name>IsValidated</name>
      <argumentList>
        <argument><name>DeviceID</name><direction>in</direction><relatedStateVariable>A_ARG_TYPE_DeviceID</relatedStateVariable></argument>
        <argument><name>Result</name><direction>out</direction><relatedStateVariable>A_ARG_TYPE_Result</relatedStateVariable></argument>
      </argumentList>
    </action>
  </actionList>
  <serviceStateTable>
    <stateVariable sendEvents="yes"><name>AuthorizationGrantedUpdateID</name><dataType>ui4</dataType></stateVariable>
    <stateVariable sendEvents="yes"><name>AuthorizationDeniedUpdateID</name><dataType>ui4</dataType></stateVariable>
    <stateVariable sendEvents="yes"><name>ValidationSucceededUpdateID</name><dataType>ui4</dataType></stateVariable>
    <stateVariable sendEvents="yes"><name>ValidationRevokedUpdateID</name><dataType>ui4</dataType></stateVariable>
    <stateVariable sendEvents="no"><name>A_ARG_TYPE_DeviceID</name><dataType>string</dataType></stateVariable>
    <stateVariable sendEvents="no"><name>A_ARG_TYPE_Result</name><dataType>int</dataType></stateVariable>
    <stateVariable sendEvents="no"><name>A_ARG_TYPE_RegistrationReqMsg</name><dataType>bin.base64</dataType></stateVariable>
    <stateVariable sendEvents="no"><name>A_ARG_TYPE_RegistrationRespMsg</name><dataType>bin.base64</dataType></stateVariable>
  </serviceStateTable>
</scpd>`

const avTransportSCPDBase = `<?xml version="1.0" encoding="utf-8"?>
<scpd xmlns="urn:schemas-upnp-org:service-1-0">
  <specVersion><major>1</major><minor>0</minor></specVersion>
  <actionList>
    <action><name>SetAVTransportURI</name></action>
    <action><name>SetNextAVTransportURI</name></action>
    <action><name>Play</name></action>
    <action><name>Pause</name></action>
	    <action><name>Stop</name></action>
	    <action><name>Next</name></action>
	    <action><name>Previous</name></action>
	    <action><name>Seek</name></action>
	    <action><name>GetTransportInfo</name></action>
	    <action><name>GetPositionInfo</name></action>
	    <action><name>GetMediaInfo</name></action>
	    <action><name>GetTransportSettings</name></action>
	    <action><name>GetDeviceCapabilities</name></action>
	    <action><name>SetPlayMode</name></action>
	    <action><name>GetCurrentTransportActions</name></action>
	  </actionList>
	  <serviceStateTable>
	    <stateVariable sendEvents="yes"><name>LastChange</name><dataType>string</dataType></stateVariable>
	    <stateVariable sendEvents="no"><name>TransportState</name><dataType>string</dataType></stateVariable>
	    <stateVariable sendEvents="no"><name>TransportStatus</name><dataType>string</dataType></stateVariable>
	    <stateVariable sendEvents="no"><name>CurrentURI</name><dataType>string</dataType></stateVariable>
	    <stateVariable sendEvents="no"><name>NextURI</name><dataType>string</dataType></stateVariable>
	    <stateVariable sendEvents="no"><name>CurrentURIMetaData</name><dataType>string</dataType></stateVariable>
	    <stateVariable sendEvents="no"><name>NextURIMetaData</name><dataType>string</dataType></stateVariable>
	    <stateVariable sendEvents="no"><name>CurrentTrackURI</name><dataType>string</dataType></stateVariable>
	    <stateVariable sendEvents="no"><name>CurrentTrackDuration</name><dataType>string</dataType></stateVariable>
	    <stateVariable sendEvents="no"><name>CurrentTrackMetaData</name><dataType>string</dataType></stateVariable>
	    <stateVariable sendEvents="no"><name>CurrentMediaDuration</name><dataType>string</dataType></stateVariable>
	    <stateVariable sendEvents="no"><name>CurrentPlayMode</name><dataType>string</dataType></stateVariable>
	    <stateVariable sendEvents="no"><name>TransportPlaySpeed</name><dataType>string</dataType></stateVariable>
	    <stateVariable sendEvents="no"><name>NumberOfTracks</name><dataType>ui4</dataType></stateVariable>
	    <stateVariable sendEvents="no"><name>PlaybackStorageMedium</name><dataType>string</dataType></stateVariable>
	    <stateVariable sendEvents="no"><name>RecordStorageMedium</name><dataType>string</dataType></stateVariable>
	    <stateVariable sendEvents="no"><name>RecordMediumWriteStatus</name><dataType>string</dataType></stateVariable>
	    <stateVariable sendEvents="no"><name>PossiblePlaybackStorageMedia</name><dataType>string</dataType></stateVariable>
	    <stateVariable sendEvents="no"><name>PossibleRecordStorageMedia</name><dataType>string</dataType></stateVariable>
	    <stateVariable sendEvents="no"><name>PossibleRecordQualityModes</name><dataType>string</dataType></stateVariable>
	    <stateVariable sendEvents="no"><name>CurrentRecordQualityMode</name><dataType>string</dataType></stateVariable>
	    <stateVariable sendEvents="no"><name>CurrentTransportActions</name><dataType>string</dataType></stateVariable>
	    <stateVariable sendEvents="no"><name>RelativeTimePosition</name><dataType>string</dataType></stateVariable>
	    <stateVariable sendEvents="no"><name>AbsoluteTimePosition</name><dataType>string</dataType></stateVariable>
	    <stateVariable sendEvents="no"><name>RelativeCounterPosition</name><dataType>i4</dataType></stateVariable>
	    <stateVariable sendEvents="no"><name>AbsoluteCounterPosition</name><dataType>i4</dataType></stateVariable>
	    <stateVariable sendEvents="no"><name>A_ARG_TYPE_InstanceID</name><dataType>ui4</dataType></stateVariable>
	    <stateVariable sendEvents="no"><name>A_ARG_TYPE_Uint32</name><dataType>ui4</dataType></stateVariable>
	    <stateVariable sendEvents="no"><name>A_ARG_TYPE_SeekMode</name><dataType>string</dataType></stateVariable>
	    <stateVariable sendEvents="no"><name>A_ARG_TYPE_SeekTarget</name><dataType>string</dataType></stateVariable>
	  </serviceStateTable>
	</scpd>`

const renderingControlSCPDBase = `<?xml version="1.0" encoding="utf-8"?>
<scpd xmlns="urn:schemas-upnp-org:service-1-0">
	  <specVersion><major>1</major><minor>0</minor></specVersion>
	  <actionList>
	    <action><name>ListPresets</name></action>
	    <action><name>SelectPreset</name></action>
	    <action><name>GetVolume</name></action>
	    <action><name>SetVolume</name></action>
	    <action><name>GetMute</name></action>
    <action><name>SetMute</name></action>
	  </actionList>
	  <serviceStateTable>
	    <stateVariable sendEvents="yes"><name>LastChange</name><dataType>string</dataType></stateVariable>
	    <stateVariable sendEvents="no"><name>Volume</name><dataType>ui2</dataType></stateVariable>
	    <stateVariable sendEvents="no"><name>Mute</name><dataType>boolean</dataType></stateVariable>
	    <stateVariable sendEvents="no"><name>A_ARG_TYPE_InstanceID</name><dataType>ui4</dataType></stateVariable>
	    <stateVariable sendEvents="no"><name>A_ARG_TYPE_Channel</name><dataType>string</dataType></stateVariable>
	    <stateVariable sendEvents="no"><name>A_ARG_TYPE_PresetName</name><dataType>string</dataType></stateVariable>
	    <stateVariable sendEvents="no"><name>PresetNameList</name><dataType>string</dataType></stateVariable>
	  </serviceStateTable>
</scpd>`

const connectionManagerSCPDBase = `<?xml version="1.0" encoding="utf-8"?>
<scpd xmlns="urn:schemas-upnp-org:service-1-0">
  <specVersion><major>1</major><minor>0</minor></specVersion>
  <actionList>
    <action><name>GetProtocolInfo</name></action>
    <action><name>GetCurrentConnectionIDs</name></action>
    <action><name>GetCurrentConnectionInfo</name></action>
    <action><name>PrepareForConnection</name></action>
    <action><name>ConnectionComplete</name></action>
  </actionList>
  <serviceStateTable>
    <stateVariable sendEvents="yes"><name>SourceProtocolInfo</name><dataType>string</dataType></stateVariable>
    <stateVariable sendEvents="yes"><name>SinkProtocolInfo</name><dataType>string</dataType></stateVariable>
    <stateVariable sendEvents="yes"><name>CurrentConnectionIDs</name><dataType>string</dataType></stateVariable>
    <stateVariable sendEvents="no"><name>A_ARG_TYPE_ConnectionStatus</name><dataType>string</dataType></stateVariable>
    <stateVariable sendEvents="no"><name>A_ARG_TYPE_ConnectionManager</name><dataType>string</dataType></stateVariable>
    <stateVariable sendEvents="no"><name>A_ARG_TYPE_Direction</name><dataType>string</dataType></stateVariable>
    <stateVariable sendEvents="no"><name>A_ARG_TYPE_ProtocolInfo</name><dataType>string</dataType></stateVariable>
    <stateVariable sendEvents="no"><name>A_ARG_TYPE_ConnectionID</name><dataType>i4</dataType></stateVariable>
    <stateVariable sendEvents="no"><name>A_ARG_TYPE_AVTransportID</name><dataType>i4</dataType></stateVariable>
    <stateVariable sendEvents="no"><name>A_ARG_TYPE_RcsID</name><dataType>i4</dataType></stateVariable>
  </serviceStateTable>
</scpd>`
