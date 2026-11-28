import Foundation
import SwiftUI

struct ContentView: View {
    @Environment(\.scenePhase) private var scenePhase
    @StateObject private var discovery = ReceiverDiscovery()
    @StateObject private var nowPlaying = MobileNowPlayingController()
    @AppStorage("lastReceiverID") private var lastReceiverID = ""
    @AppStorage("lastReceiverName") private var lastReceiverName = ""
    @AppStorage("lastReceiverURL") private var lastReceiverURL = ""
    @State private var connectedURL: URL?
    @State private var showingPicker = true
    @State private var reconnectAttempted = false
    @State private var allowDiscoveryAutoConnect = true
    @State private var pickerMessage = ""
    @State private var reconnectPolicy = ReceiverReconnectPolicy()
    @State private var pendingReceiverURL: URL?

    var body: some View {
        ZStack {
            Color.caatvBackground.ignoresSafeArea()
            if let connectedURL {
                ReceiverWebView(
                    url: connectedURL,
                    mediaController: nowPlaying,
                    openDevicePicker: {
                        showPicker(allowAutomatic: false)
                    },
                    connectionFailed: {
                        showPicker(allowAutomatic: true)
                        pickerMessage = "电脑暂时无法连接，正在重新查找…"
                    }
                )
                .ignoresSafeArea()
                .accessibilityHidden(showingPicker)
                .allowsHitTesting(!showingPicker)
            }
            if showingPicker {
                DevicePickerView(
                    discovery: discovery,
                    message: pickerMessage,
                    lastReceiverID: lastReceiverID,
                    returnToRemote: connectedURL == nil ? nil : { showingPicker = false },
                    connect: connect,
                    connectManual: connectManual
                )
            }
        }
        .onAppear {
            discovery.start()
            reconnectLastReceiver()
        }
        .onReceive(discovery.$receivers) { receivers in
            reconnectDiscoveredReceiver(receivers)
        }
        .onChange(of: scenePhase) { phase in
            if phase == .active {
                discovery.refresh()
            } else {
                reconnectPolicy.invalidate()
                pendingReceiverURL = nil
                discovery.stop()
            }
        }
    }

    private func showPicker(allowAutomatic: Bool) {
        reconnectPolicy.invalidate()
        pendingReceiverURL = nil
        if allowAutomatic {
            nowPlaying.clear()
            connectedURL = nil
        }
        allowDiscoveryAutoConnect = allowAutomatic
        showingPicker = true
        pickerMessage = ""
        if allowAutomatic { discovery.refresh() } else { discovery.start() }
    }

    private func reconnectDiscoveredReceiver(_ receivers: [CAATVReceiver]) {
        guard !showingPicker || allowDiscoveryAutoConnect else { return }
        guard let receiver = receivers.first(where: {
            ReceiverReconnectPolicy.shouldReconnect(
                expectedID: lastReceiverID, currentURL: connectedURL,
                allowAutomatic: allowDiscoveryAutoConnect,
                candidateID: $0.id, candidateURL: $0.remoteURL)
        }), pendingReceiverURL != receiver.remoteURL else { return }
        let attempt = reconnectPolicy.beginAttempt()
        let expectedID = lastReceiverID
        pendingReceiverURL = receiver.remoteURL
        Task {
            let verified = await probeReceiver(receiver.remoteURL, expectedID: expectedID)
            guard reconnectPolicy.isCurrent(attempt) else { return }
            pendingReceiverURL = nil
            if let verified { connect(verified) }
        }
    }

    private func connect(_ receiver: CAATVReceiver) {
        let attempt = reconnectPolicy.beginAttempt()
        pendingReceiverURL = nil
        allowDiscoveryAutoConnect = false
        lastReceiverID = receiver.id
        lastReceiverName = receiver.name
        lastReceiverURL = receiver.remoteURL.absoluteString
        if let connectedURL, connectedURL != receiver.remoteURL { nowPlaying.clear() }
        connectedURL = receiver.remoteURL
        showingPicker = false
        pickerMessage = ""
        if receiver.id.hasPrefix("http://") || receiver.id.hasPrefix("https://") {
            Task {
                guard let identified = await probeReceiver(receiver.remoteURL),
                      reconnectPolicy.isCurrent(attempt), connectedURL == receiver.remoteURL else { return }
                lastReceiverID = identified.id
                lastReceiverName = identified.name
                reconnectDiscoveredReceiver(discovery.receivers)
            }
        }
    }

    private func connectManual(_ value: String) {
        guard let url = normalizedManualURL(value) else {
            pickerMessage = "请输入有效的电脑 IP 或 URL"
            return
        }
        connect(CAATVReceiver(id: url.absoluteString, serviceName: url.absoluteString,
            name: "手动连接", host: url.host ?? "", port: url.port ?? 4545, remoteURL: url))
    }

    private func reconnectLastReceiver() {
        guard !reconnectAttempted else { return }
        reconnectAttempted = true
        guard let url = URL(string: lastReceiverURL), !lastReceiverURL.isEmpty else { return }
        pickerMessage = "正在重连 \(lastReceiverName.isEmpty ? "上次的电脑" : lastReceiverName)…"
        let attempt = reconnectPolicy.beginAttempt()
        let expectedID = lastReceiverID
        Task {
            let receiver = await probeReceiver(url, expectedID: expectedID)
            guard reconnectPolicy.isCurrent(attempt), showingPicker,
                  allowDiscoveryAutoConnect, connectedURL == nil else { return }
            if let receiver {
                connect(receiver)
            } else {
                pickerMessage = "上次的电脑不在线，正在发现附近设备…"
            }
        }
    }

    private func probeReceiver(_ remoteURL: URL, expectedID: String = "") async -> CAATVReceiver? {
        guard var components = URLComponents(url: remoteURL, resolvingAgainstBaseURL: false) else {
            return nil
        }
        components.path = "/api/bootstrap"
        components.query = nil
        components.fragment = nil
        guard let apiURL = components.url else { return nil }
        var request = URLRequest(url: apiURL)
        request.timeoutInterval = 1.5
        request.cachePolicy = .reloadIgnoringLocalCacheData
        do {
            let (data, response) = try await URLSession.shared.data(for: request)
            guard let http = response as? HTTPURLResponse, (200...299).contains(http.statusCode),
                  let actualURL = response.url, actualURL.host == apiURL.host,
                  actualURL.port == apiURL.port, actualURL.scheme == apiURL.scheme,
                  let bootstrap = try JSONSerialization.jsonObject(with: data) as? [String: Any],
                  let id = bootstrap["hostId"] as? String,
                  ReceiverReconnectPolicy.accepts(expectedID: expectedID, actualID: id) else { return nil }
            return CAATVReceiver(id: id, serviceName: id,
                name: bootstrap["deviceName"] as? String ?? "CAATV", host: remoteURL.host ?? "",
                port: remoteURL.port ?? 4545, remoteURL: remoteURL)
        } catch {
            return nil
        }
    }

    private func normalizedManualURL(_ raw: String) -> URL? {
        var value = raw.trimmingCharacters(in: .whitespacesAndNewlines)
        guard !value.isEmpty else { return nil }
        if !value.hasPrefix("http://") && !value.hasPrefix("https://") {
            value = "http://" + value
        }
        guard var components = URLComponents(string: value), components.host != nil else {
            return nil
        }
        if components.port == nil { components.port = 4545 }
        if components.path.isEmpty || components.path == "/" { components.path = "/remote" }
        return components.url
    }
}

private struct DevicePickerView: View {
    @ObservedObject var discovery: ReceiverDiscovery
    let message: String
    let lastReceiverID: String
    let returnToRemote: (() -> Void)?
    let connect: (CAATVReceiver) -> Void
    let connectManual: (String) -> Void
    @State private var manualAddress = ""

    var body: some View {
        NavigationStack {
            List {
                Section {
                    HStack(spacing: 12) {
                        Image(systemName: discovery.receivers.isEmpty
                              ? "antenna.radiowaves.left.and.right"
                              : "checkmark.circle.fill")
                            .foregroundStyle(discovery.receivers.isEmpty
                                             ? Color.secondary
                                             : Color.primary)
                            .accessibilityHidden(true)
                        Text(message.isEmpty ? discovery.status : message)
                            .font(.subheadline)
                            .foregroundStyle(.secondary)
                    }
                    .frame(minHeight: 44)
                }

                Section("附近设备") {
                    if discovery.receivers.isEmpty {
                        Text("暂未发现电脑")
                            .foregroundStyle(.secondary)
                            .frame(minHeight: 44)
                    } else {
                        ForEach(discovery.receivers) { receiver in
                            Button {
                                connect(receiver)
                            } label: {
                                HStack(spacing: 12) {
                                    Circle()
                                        .fill(Color.primary)
                                        .frame(width: 8, height: 8)
                                        .accessibilityHidden(true)
                                    VStack(alignment: .leading, spacing: 3) {
                                        Text(receiver.name)
                                            .font(.body.weight(.medium))
                                            .foregroundStyle(.primary)
                                        Text("\(receiver.host):\(receiver.port)")
                                            .font(.caption)
                                            .foregroundStyle(.secondary)
                                    }
                                    Spacer(minLength: 8)
                                    if receiver.id == lastReceiverID {
                                        Text("上次连接")
                                            .font(.caption)
                                            .foregroundStyle(.secondary)
                                    }
                                    Image(systemName: "chevron.right")
                                        .font(.caption.weight(.semibold))
                                        .foregroundStyle(.tertiary)
                                        .accessibilityHidden(true)
                                }
                                .contentShape(Rectangle())
                                .frame(minHeight: 44)
                            }
                            .buttonStyle(.plain)
                            .accessibilityLabel("连接到 \(receiver.name)")
                        }
                    }
                }

                Section {
                    TextField("192.168.1.20:4545", text: $manualAddress)
                        .textInputAutocapitalization(.never)
                        .autocorrectionDisabled()
                        .keyboardType(.URL)
                        .textContentType(.URL)
                        .submitLabel(.go)
                        .onSubmit { connectManual(manualAddress) }
                    Button("连接") { connectManual(manualAddress) }
                        .disabled(manualAddress.trimmingCharacters(in: .whitespacesAndNewlines).isEmpty)
                } header: {
                    Text("手动连接")
                } footer: {
                    Text("自动发现不可用时，输入电脑端显示的局域网地址。")
                }
            }
            .listStyle(.insetGrouped)
            .navigationTitle("选择电脑")
            .toolbar {
                if let returnToRemote {
                    ToolbarItem(placement: .navigationBarLeading) {
                        Button("返回遥控器", action: returnToRemote)
                    }
                }
                ToolbarItem(placement: .navigationBarTrailing) {
                    Button {
                        discovery.refresh()
                    } label: {
                        Label("刷新", systemImage: "arrow.clockwise")
                    }
                }
            }
            .refreshable { discovery.refresh() }
        }
        .tint(.primary)
    }
}

private extension Color {
    static let caatvBackground = Color(uiColor: .systemBackground)
}
