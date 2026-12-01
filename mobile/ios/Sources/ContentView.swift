import Foundation
import SwiftUI

struct ContentView: View {
    @Environment(\.scenePhase) private var scenePhase
    @StateObject private var discovery = ReceiverDiscovery()
    @StateObject private var nowPlaying = MobileNowPlayingController()
    @AppStorage("lastReceiverID") private var lastReceiverID = ""
    @AppStorage("lastReceiverName") private var lastReceiverName = ""
    @AppStorage("lastReceiverURL") private var lastReceiverURL = ""
    @AppStorage("lastReceiverFallbackURL") private var lastReceiverFallbackURL = ""
    @State private var connectedURL: URL?
    @State private var showingPicker = true
    @State private var foreground = false
    @State private var allowDiscoveryAutoConnect = true
    @State private var pickerMessage = ""
    @State private var reconnectPolicy = ReceiverReconnectPolicy()
    @State private var selectedTarget: CAATVReceiver?
    @State private var reconnectTask: Task<Void, Never>?

    var body: some View {
        ZStack {
            Color.caatvBackground.ignoresSafeArea()
            if let connectedURL {
                ReceiverWebView(
                    url: connectedURL,
                    mediaController: nowPlaying,
                    openDevicePicker: {
                        guard self.connectedURL == connectedURL, !showingPicker else { return }
                        showPicker(allowAutomatic: false)
                    },
                    connectionFailed: { remoteFailed(connectedURL) },
                    pageLoaded: {
                        if self.connectedURL == connectedURL && !showingPicker { reconnectPolicy.resetDelay() }
                    }
                )
                .id(lastReceiverID + "|" + connectedURL.absoluteString)
                .ignoresSafeArea()
                .accessibilityHidden(showingPicker)
                .allowsHitTesting(!showingPicker)
            }
            if showingPicker {
                DevicePickerView(
                    discovery: discovery,
                    message: pickerMessage,
                    lastReceiverID: lastReceiverID,
                    returnToRemote: connectedURL == nil ? nil : returnToRemote,
                    stopRetry: allowDiscoveryAutoConnect && (selectedTarget != nil || !lastReceiverURL.isEmpty)
                        ? { showPicker(allowAutomatic: false) } : nil,
                    connect: selectReceiver,
                    connectManual: connectManual
                )
            }
        }
        .onAppear { setForeground(scenePhase == .active) }
        .onDisappear { setForeground(false) }
        .onReceive(discovery.$receivers) { receivers in
            guard foreground, !showingPicker, let receiver = receivers.first(where: {
                ReceiverReconnectPolicy.shouldReconnect(
                    expectedID: lastReceiverID, currentURL: connectedURL,
                    allowAutomatic: false, candidateID: $0.id, candidateURL: $0.remoteURL)
            }) else { return }
            probeAddresses([receiver.remoteURL], expectedID: lastReceiverID, recovering: false)
        }
        .onChange(of: scenePhase) { setForeground($0 == .active) }
    }

    private func setForeground(_ active: Bool) {
        guard foreground != active else { return }
        foreground = active
        if active {
            discovery.refresh()
            reconnectLastReceiver()
        } else {
            cancelReconnect()
            discovery.stop()
        }
    }

    private func cancelReconnect() {
        reconnectPolicy.invalidate()
        reconnectTask?.cancel()
        reconnectTask = nil
    }

    private func showPicker(allowAutomatic: Bool) {
        cancelReconnect()
        selectedTarget = nil
        allowDiscoveryAutoConnect = allowAutomatic
        showingPicker = true
        pickerMessage = ""
        if foreground {
            if allowAutomatic { discovery.refresh() } else { discovery.start() }
        }
    }

    private func remoteFailed(_ url: URL) {
        guard connectedURL == url else { return }
        nowPlaying.clear()
        connectedURL = nil
        if !showingPicker {
            showPicker(allowAutomatic: true)
            scheduleRetry()
        }
    }

    private func returnToRemote() {
        cancelReconnect()
        selectedTarget = nil
        allowDiscoveryAutoConnect = false
        showingPicker = false
    }

    private func selectReceiver(_ receiver: CAATVReceiver) {
        cancelReconnect()
        reconnectPolicy.resetDelay()
        selectedTarget = receiver
        allowDiscoveryAutoConnect = true
        reconnectLastReceiver()
    }

    private func connect(_ receiver: CAATVReceiver) {
        cancelReconnect()
        if let target = selectedTarget, target.id == target.remoteURL.absoluteString {
            lastReceiverFallbackURL = target.remoteURL.absoluteString
        } else if lastReceiverID != receiver.id &&
                    !(lastReceiverID == lastReceiverURL && lastReceiverURL == receiver.remoteURL.absoluteString) {
            lastReceiverFallbackURL = ""
        } else if lastReceiverFallbackURL.isEmpty {
            // The old single-address preference may contain a manually entered address.
            lastReceiverFallbackURL = lastReceiverURL
        }
        selectedTarget = nil
        allowDiscoveryAutoConnect = false
        if connectedURL != receiver.remoteURL || lastReceiverID != receiver.id { nowPlaying.clear() }
        lastReceiverID = receiver.id
        lastReceiverName = receiver.name
        lastReceiverURL = receiver.remoteURL.absoluteString
        connectedURL = receiver.remoteURL
        showingPicker = false
        pickerMessage = ""
    }

    private func connectManual(_ value: String) {
        guard let url = normalizedManualURL(value) else {
            pickerMessage = "请输入有效的电脑 IP 或 URL"
            return
        }
        selectReceiver(CAATVReceiver(id: url.absoluteString, serviceName: url.absoluteString,
            name: "手动连接", host: url.host ?? "", port: url.port ?? 4545, remoteURL: url))
    }

    private func reconnectLastReceiver() {
        guard foreground, showingPicker, allowDiscoveryAutoConnect, reconnectTask == nil,
              (selectedTarget != nil || !lastReceiverURL.isEmpty),
              let url = selectedTarget?.remoteURL ?? URL(string: lastReceiverURL) else { return }
        let expectedID = selectedTarget?.id ?? lastReceiverID
        var addresses = [url]
        if selectedTarget == nil, !lastReceiverFallbackURL.isEmpty,
           let fallback = URL(string: lastReceiverFallbackURL), fallback != url { addresses.append(fallback) }
        if let discovered = discovery.receivers.first(where: { $0.id == expectedID }),
           !addresses.contains(discovered.remoteURL) { addresses.append(discovered.remoteURL) }
        let name = selectedTarget.map { $0.id == $0.remoteURL.absoluteString ? $0.host : $0.name } ?? lastReceiverName
        pickerMessage = "正在连接 \(name.isEmpty ? "上次的电脑" : name)…"
        probeAddresses(addresses, expectedID: expectedID, recovering: true)
    }

    private func probeAddresses(_ addresses: [URL], expectedID: String, recovering: Bool) {
        guard let attempt = reconnectPolicy.beginProbe() else { return }
        reconnectTask = Task { @MainActor in
            for url in addresses {
                guard !Task.isCancelled else { return }
                let receiver = await probeReceiver(url, expectedID: expectedID)
                guard !Task.isCancelled, reconnectPolicy.isCurrent(attempt) else { return }
                if let receiver, recovering || discovery.receivers.contains(where: {
                    $0.id == expectedID && $0.remoteURL == receiver.remoteURL
                }) {
                    connect(receiver)
                    return
                }
            }
            guard reconnectPolicy.finishProbe(attempt) else { return }
            reconnectTask = nil
            if recovering { scheduleRetry() }
        }
    }

    private func scheduleRetry() {
        guard foreground, showingPicker, allowDiscoveryAutoConnect, reconnectTask == nil else { return }
        let seconds = reconnectPolicy.nextRetrySeconds()
        pickerMessage = "电脑暂时无法连接，\(seconds) 秒后自动重试"
        reconnectTask = Task { @MainActor in
            do { try await Task.sleep(nanoseconds: UInt64(seconds) * 1_000_000_000) }
            catch { return }
            guard !Task.isCancelled else { return }
            reconnectTask = nil
            reconnectLastReceiver()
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
    let stopRetry: (() -> Void)?
    let connect: (CAATVReceiver) -> Void
    let connectManual: (String) -> Void
    @FocusState private var editingAddress: Bool
    @State private var manualAddress = ""

    private func submitAddress() {
        editingAddress = false
        connectManual(manualAddress)
    }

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
                    if let stopRetry {
                        Button("停止自动重连", action: stopRetry)
                    }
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
                        .focused($editingAddress)
                        .onChange(of: editingAddress) { if $0 { stopRetry?() } }
                        .onSubmit { submitAddress() }
                    Button("连接") { submitAddress() }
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
