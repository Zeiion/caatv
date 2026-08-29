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

    private let browser = NetServiceBrowser()
    private var services: [String: NetService] = [:]
    private var resolved: [String: CAATVReceiver] = [:]
    private var running = false

    override init() {
        super.init()
        browser.delegate = self
    }

    func start() {
        guard !running else { return }
        running = true
        status = "正在自动发现同一 Wi-Fi 下的电脑…"
        browser.searchForServices(ofType: "_caatv._tcp.", inDomain: "local.")
    }

    func stop() {
        guard running else { return }
        browser.stop()
        running = false
    }

    func refresh() {
        stop()
        services.values.forEach { $0.stop() }
        services.removeAll()
        resolved.removeAll()
        publish()
        DispatchQueue.main.asyncAfter(deadline: .now() + 0.2) { [weak self] in
            self?.start()
        }
    }

    private func consume(_ service: NetService) {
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
        status = "正在自动发现同一 Wi-Fi 下的电脑…"
    }

    func netServiceBrowser(
        _ browser: NetServiceBrowser,
        didFind service: NetService,
        moreComing: Bool
    ) {
        services[service.name] = service
        service.delegate = self
        service.resolve(withTimeout: 4)
    }

    func netServiceBrowser(
        _ browser: NetServiceBrowser,
        didRemove service: NetService,
        moreComing: Bool
    ) {
        services.removeValue(forKey: service.name)
        resolved.removeValue(forKey: service.name)
        publish()
    }

    func netServiceBrowser(
        _ browser: NetServiceBrowser,
        didNotSearch errorDict: [String: NSNumber]
    ) {
        running = false
        status = "自动发现不可用，可检查本地网络权限或使用手动地址"
    }

    func netServiceBrowserDidStopSearch(_ browser: NetServiceBrowser) {
        running = false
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
        services.removeValue(forKey: sender.name)
    }
}
