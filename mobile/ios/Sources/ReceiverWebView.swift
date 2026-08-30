import SwiftUI
import WebKit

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
        coordinator.mediaController.clear()
        webView.navigationDelegate = nil
    }

    final class Coordinator: NSObject, WKScriptMessageHandler, WKNavigationDelegate {
        var loadedURL: URL?
        let mediaController: MobileNowPlayingController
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

        func userContentController(
            _ userContentController: WKUserContentController,
            didReceive message: WKScriptMessage
        ) {
            guard message.frameInfo.isMainFrame else { return }
            if message.name == "caatvDevicePicker" {
                openDevicePicker()
                return
            }
            guard message.name == "caatvMediaSession", let loadedURL else { return }
            let configuration = message.body as? String ?? ""
            if configuration.isEmpty {
                mediaController.clear()
                return
            }
            guard Self.sameOrigin(message.frameInfo.securityOrigin, loadedURL) else { return }
            mediaController.configure(configuration, pageURL: loadedURL)
        }

        func webView(
            _ webView: WKWebView,
            didFailProvisionalNavigation navigation: WKNavigation?,
            withError error: Error
        ) {
            mediaController.clear()
            connectionFailed()
        }

        func webView(
            _ webView: WKWebView,
            didFail navigation: WKNavigation?,
            withError error: Error
        ) {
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
