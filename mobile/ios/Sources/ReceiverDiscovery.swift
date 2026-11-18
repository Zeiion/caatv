import Combine
import Foundation

struct CAATVReceiver: Identifiable, Hashable {
    let id: String
    let serviceName: String
    let name: String
    let host: String
    let port: Int
    let remoteURL: URL
}

final class ReceiverDiscovery: NSObject, ObservableObject {
    @Published private(set) var receivers: [CAATVReceiver] = []
    @Published private(set) var status = "正在自动发现同一 Wi-Fi 下的电脑…"

    private var browser: NetServiceBrowser?
    private var services: [String: NetService] = [:]
    private var resolved: [String: CAATVReceiver] = [:]
    private var running = false
    private var resolveTimer: Timer?
    private var restartWork: DispatchWorkItem?

    func start() {
        guard !running else { return }
        restartWork?.cancel()
        restartWork = nil
        running = true
        status = "正在自动发现同一 Wi-Fi 下的电脑…"
        let browser = NetServiceBrowser()
        browser.delegate = self
        self.browser = browser
        browser.searchForServices(ofType: "_caatv._tcp.", inDomain: "local.")
        let timer = Timer(timeInterval: 10, repeats: true) { [weak self] _ in
            guard let self, self.running else { return }
            self.services.values.forEach { $0.resolve(withTimeout: 4) }
        }
        resolveTimer = timer
        RunLoop.main.add(timer, forMode: .common)
    }

    func stop() {
        restartWork?.cancel()
        restartWork = nil
        resolveTimer?.invalidate()
        resolveTimer = nil
        running = false
        browser?.delegate = nil
        browser?.stop()
        browser = nil
        services.values.forEach {
            $0.delegate = nil
            $0.stopMonitoring()
            $0.stop()
        }
        services.removeAll()
    }

    func refresh() {
        stop()
        resolved.removeAll()
        publish()
        let work = DispatchWorkItem { [weak self] in
            self?.start()
        }
        restartWork = work
        DispatchQueue.main.asyncAfter(deadline: .now() + 0.2, execute: work)
    }

    private func consume(_ service: NetService) {
        guard running, services[service.name] === service else { return }
        let txt = service.txtRecordData().map(NetService.dictionary(fromTXTRecord:)) ?? [:]
        let values = txt.mapValues { String(data: $0, encoding: .utf8) ?? "" }
        if let proto = values["proto"], !proto.isEmpty, proto.lowercased() != "caatv" {
            return
        }

        let id = nonEmpty(values["id"]) ?? service.name
        let name = nonEmpty(values["device"]) ?? service.name
        let path = nonEmpty(values["path"]) ?? "/remote"
        let host = (service.hostName ?? "").trimmingCharacters(in: CharacterSet(charactersIn: "."))
        let port = service.port > 0 ? service.port : 4545

        let remoteURL: URL?
        if !host.isEmpty {
            var components = URLComponents()
            components.scheme = "http"
            components.host = host
            components.port = port
            components.path = path.hasPrefix("/") ? path : "/" + path
            remoteURL = components.url
        } else {
            remoteURL = nonEmpty(values["url"]).flatMap(URL.init(string:))
        }
        guard let remoteURL else { return }

        resolved[service.name] = CAATVReceiver(
            id: id,
            serviceName: service.name,
            name: name,
            host: host,
            port: port,
            remoteURL: remoteURL
        )
        publish()
        status = "发现 \(receivers.count) 台 CAATV 电脑"
    }

    private func publish() {
        receivers = resolved.values.sorted {
            $0.name.localizedCaseInsensitiveCompare($1.name) == .orderedAscending
        }
    }

    private func nonEmpty(_ value: String?) -> String? {
        guard let value = value?.trimmingCharacters(in: .whitespacesAndNewlines),
              !value.isEmpty else { return nil }
        return value
    }
}

extension ReceiverDiscovery: NetServiceBrowserDelegate {
    func netServiceBrowserWillSearch(_ browser: NetServiceBrowser) {
        guard running, self.browser === browser else { return }
        status = "正在自动发现同一 Wi-Fi 下的电脑…"
    }

    func netServiceBrowser(
        _ browser: NetServiceBrowser,
        didFind service: NetService,
        moreComing: Bool
    ) {
        guard running, self.browser === browser else { return }
        services[service.name]?.stopMonitoring()
        services[service.name]?.stop()
        services[service.name] = service
        service.delegate = self
        service.resolve(withTimeout: 4)
        service.startMonitoring()
    }

    func netServiceBrowser(
        _ browser: NetServiceBrowser,
        didRemove service: NetService,
        moreComing: Bool
    ) {
        guard running, self.browser === browser else { return }
        services[service.name]?.stopMonitoring()
        services[service.name]?.stop()
        services.removeValue(forKey: service.name)
        resolved.removeValue(forKey: service.name)
        publish()
    }

    func netServiceBrowser(
        _ browser: NetServiceBrowser,
        didNotSearch errorDict: [String: NSNumber]
    ) {
        guard self.browser === browser else { return }
        stop()
        status = "自动发现不可用，可检查本地网络权限或使用手动地址"
    }

    func netServiceBrowserDidStopSearch(_ browser: NetServiceBrowser) {
        if self.browser === browser { stop() }
    }
}

extension ReceiverDiscovery: NetServiceDelegate {
    func netServiceDidResolveAddress(_ sender: NetService) {
        consume(sender)
    }

    func netService(_ sender: NetService, didUpdateTXTRecord data: Data) {
        consume(sender)
    }

    func netService(
        _ sender: NetService,
        didNotResolve errorDict: [String: NSNumber]
    ) {
        guard running, services[sender.name] === sender else { return }
        // Keep the service so a later resolve can recover after DHCP changes.
    }
}
