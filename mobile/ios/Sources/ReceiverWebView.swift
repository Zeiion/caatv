import SwiftUI
import WebKit
import CoreMotion

@MainActor
struct ReceiverWebView: UIViewRepresentable {
    let url: URL
    let mediaController: MobileNowPlayingController
    let openDevicePicker: () -> Void
    let connectionFailed: () -> Void

    func makeCoordinator() -> Coordinator {
        Coordinator(
            mediaController: mediaController,
            openDevicePicker: openDevicePicker,
            connectionFailed: connectionFailed
        )
    }

    func makeUIView(context: Context) -> WKWebView {
        let controller = WKUserContentController()
        controller.add(context.coordinator, name: "caatvDevicePicker")
        controller.add(context.coordinator, name: "caatvMediaSession")
        controller.add(context.coordinator, name: "caatvMotionSensor")
        controller.addUserScript(WKUserScript(
            source: """
            window.CAATVNative = window.CAATVNative || {};
            window.CAATVNative.openDevicePicker = function () {
              window.webkit.messageHandlers.caatvDevicePicker.postMessage({});
            };
            window.CAATVNative.configureMediaSession = function (configuration) {
              window.webkit.messageHandlers.caatvMediaSession.postMessage(String(configuration || ""));
            };
            window.CAATVNative.clearMediaSession = function () {
              window.webkit.messageHandlers.caatvMediaSession.postMessage("");
            };
            window.CAATVNative.setMotionSensorEnabled = function (enabled) {
              window.webkit.messageHandlers.caatvMotionSensor.postMessage(Boolean(enabled));
              return true;
            };
            """,
            injectionTime: .atDocumentStart,
            forMainFrameOnly: true
        ))

        let configuration = WKWebViewConfiguration()
        configuration.websiteDataStore = .default()
        configuration.userContentController = controller
        configuration.allowsInlineMediaPlayback = true
        configuration.mediaTypesRequiringUserActionForPlayback = []

        let webView = WKWebView(frame: .zero, configuration: configuration)
        context.coordinator.webView = webView
        webView.navigationDelegate = context.coordinator
        webView.allowsBackForwardNavigationGestures = true
        webView.scrollView.contentInsetAdjustmentBehavior = .never
        webView.isOpaque = false
        webView.backgroundColor = UIColor(red: 11 / 255, green: 11 / 255, blue: 12 / 255, alpha: 1)
        webView.load(URLRequest(url: url, cachePolicy: .reloadRevalidatingCacheData))
        context.coordinator.loadedURL = url
        return webView
    }

    func updateUIView(_ webView: WKWebView, context: Context) {
        guard context.coordinator.loadedURL != url else { return }
        context.coordinator.loadedURL = url
        webView.load(URLRequest(url: url, cachePolicy: .reloadRevalidatingCacheData))
    }

    static func dismantleUIView(_ webView: WKWebView, coordinator: Coordinator) {
        webView.configuration.userContentController.removeScriptMessageHandler(
            forName: "caatvDevicePicker"
        )
        webView.configuration.userContentController.removeScriptMessageHandler(
            forName: "caatvMediaSession"
        )
        webView.configuration.userContentController.removeScriptMessageHandler(
            forName: "caatvMotionSensor"
        )
        coordinator.stopMotionSensor()
        coordinator.mediaController.clear()
        webView.navigationDelegate = nil
    }

    @MainActor
    final class Coordinator: NSObject, WKScriptMessageHandler, WKNavigationDelegate {
        var loadedURL: URL?
        weak var webView: WKWebView?
        let mediaController: MobileNowPlayingController
        private let motionManager = CMMotionManager()
        private let openDevicePicker: () -> Void
        private let connectionFailed: () -> Void

        init(
            mediaController: MobileNowPlayingController,
            openDevicePicker: @escaping () -> Void,
            connectionFailed: @escaping () -> Void
        ) {
            self.mediaController = mediaController
            self.openDevicePicker = openDevicePicker
            self.connectionFailed = connectionFailed
        }

        nonisolated func userContentController(
            _ userContentController: WKUserContentController,
            didReceive message: WKScriptMessage
        ) {
            Task { @MainActor [weak self] in
                self?.handleScriptMessage(message)
            }
        }

        private func handleScriptMessage(_ message: WKScriptMessage) {
            guard message.frameInfo.isMainFrame,
                  let loadedURL,
                  Self.sameOrigin(message.frameInfo.securityOrigin, loadedURL) else { return }
            if message.name == "caatvDevicePicker" {
                openDevicePicker()
                return
            }
            if message.name == "caatvMotionSensor" {
                if (message.body as? Bool) == true {
                    startMotionSensor()
                } else {
                    stopMotionSensor()
                }
                return
            }
            guard message.name == "caatvMediaSession" else { return }
            let configuration = message.body as? String ?? ""
            if configuration.isEmpty {
                mediaController.clear()
                return
            }
            mediaController.configure(configuration, pageURL: loadedURL)
        }

        private func startMotionSensor() {
            guard motionManager.isAccelerometerAvailable else {
                dispatchMotionPayload(["error": "unavailable"])
                return
            }
            if motionManager.isAccelerometerActive { return }
            motionManager.accelerometerUpdateInterval = 1.0 / 30.0
            motionManager.startAccelerometerUpdates(to: .main) { [weak self] data, error in
                guard let self else { return }
                if error != nil {
                    self.dispatchMotionPayload(["error": "unavailable"])
                    self.stopMotionSensor()
                    return
                }
                guard let acceleration = data?.acceleration else { return }
                let gravity = 9.80665
                self.dispatchMotionPayload([
                    "x": acceleration.x * gravity,
                    "y": acceleration.y * gravity,
                    "z": acceleration.z * gravity,
                ])
            }
        }

        func stopMotionSensor() {
            motionManager.stopAccelerometerUpdates()
        }

        private func dispatchMotionPayload(_ payload: [String: Any]) {
            guard JSONSerialization.isValidJSONObject(payload),
                  let data = try? JSONSerialization.data(withJSONObject: payload),
                  let json = String(data: data, encoding: .utf8) else { return }
            webView?.evaluateJavaScript(
                "window.CAATVNativeMotion && window.CAATVNativeMotion(\(json))"
            )
        }

        nonisolated func webView(
            _ webView: WKWebView,
            didFailProvisionalNavigation navigation: WKNavigation?,
            withError error: Error
        ) {
            Task { @MainActor [weak self] in
                self?.handleNavigationFailure(webView, error: error)
            }
        }

        nonisolated func webView(
            _ webView: WKWebView,
            didFail navigation: WKNavigation?,
            withError error: Error
        ) {
            Task { @MainActor [weak self] in
                self?.handleNavigationFailure(webView, error: error)
            }
        }

        private func handleNavigationFailure(_ failedWebView: WKWebView, error: Error) {
            let failure = error as NSError
            guard failure.code != NSURLErrorCancelled,
                  failedWebView === webView, let loadedURL else { return }
            let failingURL = failure.userInfo[NSURLErrorFailingURLErrorKey] as? URL
                ?? (failure.userInfo[NSURLErrorFailingURLStringErrorKey] as? String).flatMap(URL.init(string:))
            if let failingURL {
                let expectedPort = loadedURL.port ?? (loadedURL.scheme == "https" ? 443 : 80)
                let failedPort = failingURL.port ?? (failingURL.scheme == "https" ? 443 : 80)
                guard failingURL.scheme?.lowercased() == loadedURL.scheme?.lowercased(),
                      failingURL.host?.lowercased() == loadedURL.host?.lowercased(),
                      failedPort == expectedPort else { return }
            }
            stopMotionSensor()
            mediaController.clear()
            connectionFailed()
        }

        private static func sameOrigin(_ origin: WKSecurityOrigin, _ url: URL) -> Bool {
            let expectedPort = url.port ?? (url.scheme?.lowercased() == "https" ? 443 : 80)
            return origin.protocol.lowercased() == url.scheme?.lowercased()
                && origin.host.lowercased() == url.host?.lowercased()
                && origin.port == expectedPort
        }
    }
}
