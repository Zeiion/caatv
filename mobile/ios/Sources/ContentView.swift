import Foundation
import SwiftUI

struct ContentView: View {
    @StateObject private var discovery = ReceiverDiscovery()
    @AppStorage("lastReceiverID") private var lastReceiverID = ""
    @AppStorage("lastReceiverName") private var lastReceiverName = ""
    @AppStorage("lastReceiverURL") private var lastReceiverURL = ""
    @State private var connectedURL: URL?
    @State private var showingPicker = true
    @State private var reconnectAttempted = false
    @State private var allowDiscoveryAutoConnect = true
    @State private var pickerMessage = ""

    var body: some View {
        ZStack {
            Color.caatvBackground.ignoresSafeArea()
            if let connectedURL, !showingPicker {
                ReceiverWebView(
                    url: connectedURL,
                    openDevicePicker: {
                        allowDiscoveryAutoConnect = false
                        showingPicker = true
                        discovery.start()
                    },
                    connectionFailed: {
                        allowDiscoveryAutoConnect = false
                        pickerMessage = "上次的电脑暂时无法连接，正在继续发现…"
                        showingPicker = true
                        discovery.start()
                    }
                )
                .ignoresSafeArea()
            } else {
                DevicePickerView(
                    discovery: discovery,
                    message: pickerMessage,
                    lastReceiverID: lastReceiverID,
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
            guard allowDiscoveryAutoConnect, showingPicker, !lastReceiverID.isEmpty,
                  let receiver = receivers.first(where: { $0.id == lastReceiverID }) else {
                return
            }
            connect(receiver)
        }
    }

    private func connect(_ receiver: CAATVReceiver) {
        allowDiscoveryAutoConnect = false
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
        lastReceiverID = url.absoluteString
        allowDiscoveryAutoConnect = false
        lastReceiverName = "手动连接"
        lastReceiverURL = url.absoluteString
        connectedURL = url
        showingPicker = false
        pickerMessage = ""
    }

    private func reconnectLastReceiver() {
        guard !reconnectAttempted else { return }
        reconnectAttempted = true
        guard let url = URL(string: lastReceiverURL), !lastReceiverURL.isEmpty else { return }
        pickerMessage = "正在重连 \(lastReceiverName.isEmpty ? "上次的电脑" : lastReceiverName)…"
        Task {
            if await reachable(url) {
                allowDiscoveryAutoConnect = false
                connectedURL = url
                showingPicker = false
                pickerMessage = ""
            } else {
                pickerMessage = "上次的电脑不在线，正在发现附近设备…"
            }
        }
    }

    private func reachable(_ remoteURL: URL) async -> Bool {
        guard var components = URLComponents(url: remoteURL, resolvingAgainstBaseURL: false) else {
            return false
        }
        components.path = "/api/bootstrap"
        components.query = nil
        guard let apiURL = components.url else { return false }
        var request = URLRequest(url: apiURL)
        request.timeoutInterval = 1.5
        request.cachePolicy = .reloadIgnoringLocalCacheData
        do {
            let (_, response) = try await URLSession.shared.data(for: request)
            return (response as? HTTPURLResponse).map { (200...299).contains($0.statusCode) } ?? false
        } catch {
            return false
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
    let connect: (CAATVReceiver) -> Void
    let connectManual: (String) -> Void
    @State private var manualAddress = ""

    var body: some View {
        ScrollView {
            VStack(alignment: .leading, spacing: 0) {
                HStack(spacing: 11) {
                    Text("C")
                        .font(.headline.bold())
                        .foregroundStyle(Color.caatvPrimaryInk)
                        .frame(width: 39, height: 39)
                        .background(Color.caatvPrimary, in: RoundedRectangle(cornerRadius: 13))
                    Text("CAATV").font(.title3.bold())
                }
                .padding(.bottom, 58)

                Text("CONNECT TO YOUR SCREEN")
                    .font(.caption2.bold())
                    .tracking(1.8)
                    .foregroundStyle(Color.caatvPrimary)
                    .padding(.bottom, 8)
                Text("选择要控制的电脑")
                    .font(.system(size: 38, weight: .bold, design: .rounded))
                    .tracking(-1.2)
                    .padding(.bottom, 13)
                Text("自动发现同一 Wi-Fi 下的 CAATV。第一次输入电脑上的配对码，以后打开 App 会自动重连。")
                    .foregroundStyle(Color.caatvMuted)
                    .lineSpacing(4)

                HStack {
                    Text(message.isEmpty ? discovery.status : message)
                        .font(.footnote.weight(.semibold))
                        .foregroundStyle(Color.caatvGreen)
                    Spacer()
                    Button("刷新") { discovery.refresh() }
                        .font(.footnote.bold())
                        .buttonStyle(.borderless)
                        .foregroundStyle(Color.caatvPrimary)
                }
                .padding(.top, 31)
                .padding(.bottom, 12)

                if discovery.receivers.isEmpty {
                    Text("附近暂时没有发现 CAATV 电脑")
                        .font(.subheadline)
                        .foregroundStyle(Color.caatvMuted)
                        .frame(maxWidth: .infinity)
                        .padding(.vertical, 28)
                        .background(Color.caatvSurface, in: RoundedRectangle(cornerRadius: 22))
                } else {
                    LazyVStack(spacing: 9) {
                        ForEach(discovery.receivers) { receiver in
                            Button {
                                connect(receiver)
                            } label: {
                                HStack(spacing: 13) {
                                    Circle()
                                        .fill(Color.caatvGreen)
                                        .frame(width: 9, height: 9)
                                    VStack(alignment: .leading, spacing: 3) {
                                        Text(receiver.name)
                                            .font(.headline)
                                            .foregroundStyle(.white)
                                        Text("\(receiver.host):\(receiver.port)")
                                            .font(.caption)
                                            .foregroundStyle(Color.caatvMuted)
                                    }
                                    Spacer()
                                    if receiver.id == lastReceiverID {
                                        Text("上次连接")
                                            .font(.caption2.bold())
                                            .foregroundStyle(Color.caatvPrimary)
                                    }
                                    Image(systemName: "chevron.right")
                                        .foregroundStyle(Color.caatvMuted)
                                }
                                .padding(.horizontal, 18)
                                .frame(maxWidth: .infinity, minHeight: 72)
                                .background(Color.caatvSurface, in: RoundedRectangle(cornerRadius: 20))
                            }
                            .buttonStyle(.plain)
                        }
                    }
                }

                Text("没有发现？手动连接")
                    .font(.headline)
                    .padding(.top, 34)
                    .padding(.bottom, 11)
                TextField("例如 192.168.1.20:4545", text: $manualAddress)
                    .textInputAutocapitalization(.never)
                    .autocorrectionDisabled()
                    .keyboardType(.URL)
                    .padding(.horizontal, 15)
                    .frame(height: 52)
                    .background(Color.caatvSurface, in: RoundedRectangle(cornerRadius: 16))
                Button {
                    connectManual(manualAddress)
                } label: {
                    Text("连接这个地址")
                        .fontWeight(.bold)
                        .frame(maxWidth: .infinity, minHeight: 54)
                        .foregroundStyle(Color.caatvPrimaryInk)
                        .background(Color.caatvPrimary, in: RoundedRectangle(cornerRadius: 16))
                }
                .buttonStyle(.plain)
                .padding(.top, 10)

                Text("自动发现依赖本地网络权限和路由器组播；组播不可用时仍可输入电脑显示的地址。")
                    .font(.caption)
                    .foregroundStyle(Color.caatvMuted)
                    .padding(.top, 18)
            }
            .padding(.horizontal, 22)
            .padding(.top, 22)
            .padding(.bottom, 34)
        }
        .background(Color.caatvBackground)
    }
}

private extension Color {
    static let caatvBackground = Color(red: 13 / 255, green: 11 / 255, blue: 32 / 255)
    static let caatvSurface = Color(red: 26 / 255, green: 22 / 255, blue: 56 / 255)
    static let caatvPrimary = Color(red: 168 / 255, green: 173 / 255, blue: 255 / 255)
    static let caatvPrimaryInk = Color(red: 20 / 255, green: 19 / 255, blue: 48 / 255)
    static let caatvMuted = Color(red: 170 / 255, green: 164 / 255, blue: 196 / 255)
    static let caatvGreen = Color(red: 102 / 255, green: 224 / 255, blue: 176 / 255)
}
