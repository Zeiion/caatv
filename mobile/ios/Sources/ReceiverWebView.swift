import SwiftUI
import WebKit

struct ReceiverWebView: UIViewRepresentable {
    let url: URL
    let openDevicePicker: () -> Void
    let connectionFailed: () -> Void

    func makeCoordinator() -> Coordinator {
        Coordinator(
            openDevicePicker: openDevicePicker,
            connectionFailed: connectionFailed
        )
    }

    func makeUIView(context: Context) -> WKWebView {
        let controller = WKUserContentController()
        controller.add(context.coordinator, name: "caatvDevicePicker")
        controller.addUserScript(WKUserScript(
            source: """
            window.CAATVNative = window.CAATVNative || {};
            window.CAATVNative.openDevicePicker = function () {
              window.webkit.messageHandlers.caatvDevicePicker.postMessage({});
            };
            """,
            injectionTime: .atDocumentStart,
            forMainFrameOnly: false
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
        webView.navigationDelegate = nil
    }

    final class Coordinator: NSObject, WKScriptMessageHandler, WKNavigationDelegate {
        var loadedURL: URL?
        private let openDevicePicker: () -> Void
        private let connectionFailed: () -> Void

        init(
            openDevicePicker: @escaping () -> Void,
            connectionFailed: @escaping () -> Void
        ) {
            self.openDevicePicker = openDevicePicker
            self.connectionFailed = connectionFailed
        }

        func userContentController(
            _ userContentController: WKUserContentController,
            didReceive message: WKScriptMessage
        ) {
            guard message.name == "caatvDevicePicker" else { return }
            openDevicePicker()
        }

        func webView(
            _ webView: WKWebView,
            didFailProvisionalNavigation navigation: WKNavigation?,
            withError error: Error
        ) {
            connectionFailed()
        }

        func webView(
            _ webView: WKWebView,
            didFail navigation: WKNavigation?,
            withError error: Error
        ) {
            connectionFailed()
        }
    }
}
