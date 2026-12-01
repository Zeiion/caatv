package com.zeiion.caatv.mobile

import android.app.Activity
import android.content.res.ColorStateList
import android.content.Intent
import android.content.pm.PackageManager
import android.content.Context
import android.graphics.drawable.GradientDrawable
import android.graphics.drawable.RippleDrawable
import android.hardware.Sensor
import android.hardware.SensorEvent
import android.hardware.SensorEventListener
import android.hardware.SensorManager
import android.net.Uri
import android.os.Build
import android.os.Bundle
import android.os.Handler
import android.os.Looper
import android.provider.Settings
import android.view.Gravity
import android.view.View
import android.view.ViewGroup
import android.webkit.JavascriptInterface
import android.webkit.ValueCallback
import android.webkit.WebChromeClient
import android.webkit.WebResourceError
import android.webkit.WebResourceResponse
import android.webkit.WebResourceRequest
import android.webkit.WebSettings
import android.webkit.WebView
import android.webkit.WebViewClient
import android.widget.Button
import android.widget.EditText
import android.widget.FrameLayout
import android.widget.LinearLayout
import android.widget.ScrollView
import android.widget.TextView
import org.json.JSONObject
import java.net.HttpURLConnection
import java.net.URL
import java.util.concurrent.Executors

class MainActivity : Activity(), ReceiverDiscovery.Callback {
    companion object {
        private const val PREFS = "caatv-mobile"
        private const val LAST_ID = "last-receiver-id"
        private const val LAST_NAME = "last-receiver-name"
        private const val LAST_URL = "last-receiver-url"
        private const val FALLBACK_URL = "last-receiver-fallback-url"
        private const val FILE_CHOOSER_REQUEST = 4401
        private const val LOCAL_NETWORK_REQUEST = 4402
        private const val LOCAL_NETWORK_PERMISSION = "android.permission.ACCESS_LOCAL_NETWORK"

        private const val BG = 0xFF101012.toInt()
        private const val SURFACE = 0xFF1C1C1E.toInt()
        private const val PRIMARY = 0xFFE8E8E8.toInt()
        private const val PRIMARY_INK = 0xFF101010.toInt()
        private const val TEXT = 0xFFF5F5F7.toInt()
        private const val MUTED = 0xFFA1A1AA.toInt()
        private const val BORDER = 0xFF38383A.toInt()
    }

    private lateinit var root: FrameLayout
    private lateinit var picker: View
    private lateinit var returnButton: Button
    private lateinit var receiverList: LinearLayout
    private lateinit var status: TextView
    private lateinit var manualAddress: EditText
    private lateinit var webView: WebView
    private lateinit var discovery: ReceiverDiscovery
    private lateinit var sensorManager: SensorManager
    private var accelerometer: Sensor? = null
    @Volatile private var motionSensorRequested = false
    private var lastMotionDispatchNanos = 0L
    private var currentReceivers = emptyList<Receiver>()
    private var loadedWebViewOnce = false
    private var webGeneration = 0L
    private var currentURL = ""
    @Volatile private var loadedPageURL = ""
    private var allowDiscoveryAutoConnect = true
    private val reconnectPolicy = ReceiverReconnectPolicy()
    private var foreground = false
    private var selectedTarget: Receiver? = null
    private val handler = Handler(Looper.getMainLooper())
    private var retryTask: Runnable? = null
    private var pickerMessage = ""
    private var discoveryMessage = "正在自动发现…"
    private lateinit var stopRetryButton: Button
    private var fileCallback: ValueCallback<Array<Uri>>? = null
    private val networkExecutor = Executors.newSingleThreadExecutor()
    private val preferences by lazy { getSharedPreferences(PREFS, MODE_PRIVATE) }
    private val motionSensorListener = object : SensorEventListener {
        override fun onSensorChanged(event: SensorEvent) {
            if (!motionSensorRequested || event.sensor.type != Sensor.TYPE_ACCELEROMETER) return
            if (event.timestamp - lastMotionDispatchNanos < 33_000_000L) return
            lastMotionDispatchNanos = event.timestamp
            dispatchMotionSample(event.values[0], event.values[1], event.values[2])
        }

        override fun onAccuracyChanged(sensor: Sensor?, accuracy: Int) = Unit
    }

    override fun onCreate(savedInstanceState: Bundle?) {
        super.onCreate(savedInstanceState)
        window.statusBarColor = BG
        window.navigationBarColor = BG
        root = FrameLayout(this).also {
            it.setBackgroundColor(BG)
            setContentView(it)
        }
        webView = createWebView()
        sensorManager = getSystemService(Context.SENSOR_SERVICE) as SensorManager
        accelerometer = sensorManager.getDefaultSensor(Sensor.TYPE_ACCELEROMETER)
        picker = createPicker()
        root.addView(webView, FrameLayout.LayoutParams(-1, -1))
        root.addView(picker, FrameLayout.LayoutParams(-1, -1))

        discovery = ReceiverDiscovery(this, this)
        requestLocalNetworkIfNeeded()
    }

    override fun onResume() {
        super.onResume()
        foreground = true
        discovery.refresh()
        reconnectLastReceiver()
        webView.onResume()
        if (motionSensorRequested && webView.visibility == View.VISIBLE) startMotionSensor()
    }

    override fun onPause() {
        foreground = false
        cancelReconnect()
        stopMotionSensor(preserveRequest = true)
        webView.onPause()
        discovery.stop()
        super.onPause()
    }

    override fun onDestroy() {
        cancelReconnect()
        stopMotionSensor(preserveRequest = false)
        discovery.stop()
        networkExecutor.shutdownNow()
        fileCallback?.onReceiveValue(null)
        fileCallback = null
        webView.removeJavascriptInterface("CAATVNative")
        webView.destroy()
        super.onDestroy()
    }

    override fun onReceiversChanged(receivers: List<Receiver>) {
        currentReceivers = receivers
        renderReceivers()
        if (!foreground || picker.visibility == View.VISIBLE) return
        val lastID = preferences.getString(LAST_ID, "").orEmpty()
        receivers.firstOrNull {
            ReceiverReconnectPolicy.shouldReconnect(lastID, currentURL,
                allowDiscoveryAutoConnect, it.id, ensureRemotePath(it.remoteURL))
        }?.let { probeAddresses(listOf(ensureRemotePath(it.remoteURL)), lastID, recovering = false) }
    }

    override fun onDiscoveryStatus(message: String) {
        discoveryMessage = message
        if (pickerMessage.isEmpty()) status.text = message
    }

    private fun setPickerMessage(message: String) {
        pickerMessage = message
        status.text = message.ifEmpty { discoveryMessage }
    }

    private fun cancelReconnect() {
        reconnectPolicy.invalidate()
        retryTask?.let(handler::removeCallbacks)
        retryTask = null
    }

    private fun createPicker(): View {
        val content = LinearLayout(this).apply {
            orientation = LinearLayout.VERTICAL
            setPadding(dp(20), dp(12), dp(20), dp(32))
            setBackgroundColor(BG)
        }
        val scroll = ScrollView(this).apply {
            isFillViewport = true
            addView(content, ViewGroup.LayoutParams(-1, -2))
        }

        returnButton = makeButton("返回遥控器", false) { returnToRemote() }.apply {
            visibility = View.GONE
        }
        content.addView(returnButton, LinearLayout.LayoutParams(-2, -2))
        stopRetryButton = makeButton("停止自动重连", false) { showPicker(false) }.apply {
            visibility = View.GONE
        }
        content.addView(stopRetryButton, LinearLayout.LayoutParams(-2, -2))
        content.isFocusableInTouchMode = true
        content.addView(TextView(this).apply {
            text = "CAATV"
            textSize = 17f
            setTextColor(TEXT)
            setTypeface(typeface, android.graphics.Typeface.BOLD)
            setPadding(0, dp(8), 0, dp(34))
        })
        content.addView(TextView(this).apply {
            text = "选择电脑"
            textSize = 28f
            setTextColor(TEXT)
            setTypeface(typeface, android.graphics.Typeface.BOLD)
            setPadding(0, 0, 0, dp(7))
        })
        content.addView(TextView(this).apply {
            text = "同一 Wi-Fi 下的 CAATV 会自动显示在这里。"
            textSize = 14f
            setTextColor(MUTED)
        })

        content.addView(TextView(this).apply {
            text = "附近设备"
            textSize = 13f
            setTextColor(MUTED)
            setPadding(0, dp(30), 0, dp(8))
        })

        val statusRow = LinearLayout(this).apply {
            orientation = LinearLayout.HORIZONTAL
            gravity = Gravity.CENTER_VERTICAL
            setPadding(0, 0, 0, dp(10))
        }
        status = TextView(this).apply {
            text = "正在自动发现…"
            textSize = 12f
            setTextColor(MUTED)
        }
        statusRow.addView(status, LinearLayout.LayoutParams(0, -2, 1f))
        statusRow.addView(makeButton("刷新", false) { discovery.refresh() })
        content.addView(statusRow)

        receiverList = LinearLayout(this).apply {
            orientation = LinearLayout.VERTICAL
        }
        content.addView(receiverList, LinearLayout.LayoutParams(-1, -2))

        content.addView(TextView(this).apply {
            text = "手动连接"
            textSize = 13f
            setTextColor(MUTED)
            setPadding(0, dp(28), 0, dp(8))
        })
        manualAddress = EditText(this).apply {
            hint = "例如 192.168.1.20:4545"
            setHintTextColor(0xFF71717A.toInt())
            setTextColor(TEXT)
            setSingleLine(true)
            setOnFocusChangeListener { _, focused ->
                if (focused && allowDiscoveryAutoConnect) showPicker(false)
            }
            setPadding(dp(15), 0, dp(15), 0)
            background = rounded(SURFACE, 11, BORDER)
        }
        content.addView(manualAddress, LinearLayout.LayoutParams(-1, dp(50)))
        content.addView(makeButton("连接", true) {
            val url = normalizeManualURL(manualAddress.text.toString())
            if (url == null) {
                setPickerMessage("请输入有效的电脑 IP 或 URL")
            } else {
                selectReceiver(Receiver(url, url, "手动连接", Uri.parse(url).host.orEmpty(), Uri.parse(url).port, url))
            }
        }.apply {
            val params = LinearLayout.LayoutParams(-1, dp(50))
            params.topMargin = dp(10)
            layoutParams = params
        })

        content.addView(TextView(this).apply {
            text = "自动发现不可用时，输入电脑端显示的局域网地址。"
            textSize = 12f
            setTextColor(MUTED)
            setPadding(0, dp(14), 0, 0)
        })
        return scroll
    }

    private fun renderReceivers() {
        receiverList.removeAllViews()
        if (currentReceivers.isEmpty()) {
            receiverList.addView(TextView(this).apply {
                text = "暂未发现电脑"
                textSize = 14f
                setTextColor(MUTED)
                gravity = Gravity.CENTER_VERTICAL
                setPadding(dp(16), 0, dp(16), 0)
                background = rounded(SURFACE, 12, BORDER)
            }, LinearLayout.LayoutParams(-1, dp(58)))
            return
        }
        val lastID = preferences.getString(LAST_ID, "").orEmpty()
        currentReceivers.forEach { receiver ->
            val suffix = if (receiver.id == lastID) "  ·  上次连接" else ""
            receiverList.addView(makeButton(
                receiver.name + "\n" + receiver.host + ":" + receiver.port + suffix,
                false,
            ) { selectReceiver(receiver) }.apply {
                gravity = Gravity.START or Gravity.CENTER_VERTICAL
                setPadding(dp(16), 0, dp(16), 0)
                isAllCaps = false
                textSize = 14f
            }, LinearLayout.LayoutParams(-1, dp(66)).apply {
                bottomMargin = dp(8)
            })
        }
    }

    @Suppress("SetJavaScriptEnabled")
    private fun createWebView(): WebView {
        webGeneration++
        return WebView(this).apply {
            visibility = View.GONE
            setBackgroundColor(BG)
            settings.javaScriptEnabled = true
            settings.domStorageEnabled = true
            settings.databaseEnabled = true
            settings.cacheMode = WebSettings.LOAD_DEFAULT
            settings.mediaPlaybackRequiresUserGesture = false
            settings.allowFileAccess = true
            settings.allowContentAccess = true
            settings.mixedContentMode = WebSettings.MIXED_CONTENT_COMPATIBILITY_MODE
            addJavascriptInterface(NativeBridge(), "CAATVNative")
            val targetWebView = this
            android.webkit.CookieManager.getInstance().apply {
                setAcceptCookie(true)
                setAcceptThirdPartyCookies(targetWebView, true)
            }
            webViewClient = object : WebViewClient() {
                override fun shouldOverrideUrlLoading(view: WebView, request: WebResourceRequest): Boolean {
                    val target = request.url
                    val connected = Uri.parse(currentURL)
                    if (request.isForMainFrame && currentURL.isNotBlank() && !sameOrigin(target, connected)) {
                        startActivity(Intent(Intent.ACTION_VIEW, target))
                        return true
                    }
                    return false
                }

                override fun onPageFinished(view: WebView, url: String) {
                    if (view !== webView || currentURL.isBlank() || !sameOrigin(Uri.parse(url), Uri.parse(currentURL))) return
                    loadedPageURL = url
                    if (picker.visibility != View.VISIBLE) reconnectPolicy.resetDelay()
                }

                override fun onReceivedError(
                    view: WebView,
                    request: WebResourceRequest,
                    error: WebResourceError,
                ) {
                    handlePageFailure(view, request)
                }

                override fun onReceivedHttpError(
                    view: WebView, request: WebResourceRequest, response: WebResourceResponse,
                ) {
                    if (response.statusCode in 500..599) handlePageFailure(view, request)
                }
            }
            webChromeClient = object : WebChromeClient() {
                override fun onShowFileChooser(
                    webView: WebView,
                    filePathCallback: ValueCallback<Array<Uri>>,
                    fileChooserParams: FileChooserParams,
                ): Boolean {
                    fileCallback?.onReceiveValue(null)
                    fileCallback = filePathCallback
                    return try {
                        startActivityForResult(fileChooserParams.createIntent().apply {
                            addCategory(Intent.CATEGORY_OPENABLE)
                            putExtra(Intent.EXTRA_ALLOW_MULTIPLE, true)
                        }, FILE_CHOOSER_REQUEST)
                        true
                    } catch (_: Exception) {
                        fileCallback = null
                        false
                    }
                }
            }
        }
    }

    private fun handlePageFailure(view: WebView, request: WebResourceRequest) {
        if (view !== webView || !request.isForMainFrame || currentURL.isEmpty() ||
            !sameOrigin(request.url, Uri.parse(currentURL))) return
        val wasViewingRemote = picker.visibility != View.VISIBLE
        currentURL = ""
        loadedPageURL = ""
        returnButton.visibility = View.GONE
        MediaControlService.clear(this)
        if (wasViewingRemote) {
            showPicker(true)
            scheduleRetry()
        }
    }

    private fun selectReceiver(receiver: Receiver) {
        cancelReconnect()
        reconnectPolicy.resetDelay()
        selectedTarget = receiver
        allowDiscoveryAutoConnect = true
        manualAddress.clearFocus()
        reconnectLastReceiver()
    }

    private fun connect(receiver: Receiver) {
        cancelReconnect()
        val manualURL = selectedTarget?.takeIf { it.id == it.remoteURL }?.remoteURL
        selectedTarget = null
        allowDiscoveryAutoConnect = false
        val url = ensureRemotePath(receiver.remoteURL)
        val lastID = preferences.getString(LAST_ID, "")
        val lastURL = preferences.getString(LAST_URL, "")
        // Old installations only stored LAST_URL, which may be a manually entered address.
        val fallback = when {
            manualURL != null -> manualURL
            lastID == receiver.id || (lastID == lastURL && lastURL == url) ->
                preferences.getString(FALLBACK_URL, lastURL)
            else -> null
        }
        preferences.edit()
            .putString(FALLBACK_URL, fallback)
            .putString(LAST_ID, receiver.id)
            .putString(LAST_NAME, receiver.name)
            .putString(LAST_URL, url)
            .apply()
        // Returning to a verified, already open receiver preserves its page and history.
        if (currentURL == url && lastID == receiver.id) {
            returnToRemote()
            return
        }
        stopMotionSensor(preserveRequest = false)
        MediaControlService.clear(this)
        if (loadedWebViewOnce) {
            val previous = webView
            webView = createWebView()
            root.removeView(previous)
            previous.removeJavascriptInterface("CAATVNative")
            previous.destroy()
            root.addView(webView, 0, FrameLayout.LayoutParams(-1, -1))
        }
        currentURL = url
        loadedPageURL = url
        picker.visibility = View.GONE
        webView.visibility = View.VISIBLE
        loadedWebViewOnce = true
        webView.loadUrl(url)
    }

    private fun reconnectLastReceiver() {
        if (!foreground || !allowDiscoveryAutoConnect || picker.visibility != View.VISIBLE ||
            retryTask != null) return
        val target = selectedTarget
        val url = target?.remoteURL ?: preferences.getString(LAST_URL, "").orEmpty()
        if (url.isEmpty()) return
        val id = target?.id ?: preferences.getString(LAST_ID, "").orEmpty()
        val discovered = currentReceivers.firstOrNull { it.id == id }
        val fallback = if (target == null) preferences.getString(FALLBACK_URL, null) else null
        val addresses = listOfNotNull(url, fallback, discovered?.remoteURL).filter { it.isNotEmpty() }.distinct()
        stopRetryButton.visibility = View.VISIBLE
        val name = when {
            target == null -> preferences.getString(LAST_NAME, "上次的电脑")
            target.id == target.remoteURL -> target.host
            else -> target.name
        }
        setPickerMessage("正在连接 " + name + "…")
        probeAddresses(addresses, id, recovering = true)
    }

    private fun probeAddresses(addresses: List<String>, expectedID: String, recovering: Boolean) {
        val attempt = reconnectPolicy.beginProbe() ?: return
        networkExecutor.execute {
            val receiver = addresses.firstNotNullOfOrNull { url ->
                if (reconnectPolicy.isCurrent(attempt)) probeReceiver(url, expectedID) else null
            }
            runOnUiThread {
                if (!reconnectPolicy.finishProbe(attempt) || !foreground || isFinishing || isDestroyed) return@runOnUiThread
                if (receiver != null && (recovering || currentReceivers.any {
                        it.id == expectedID && it.remoteURL == receiver.remoteURL
                    })) {
                    connect(receiver)
                } else if (recovering) {
                    scheduleRetry()
                }
            }
        }
    }

    private fun scheduleRetry() {
        if (!foreground || !allowDiscoveryAutoConnect || retryTask != null) return
        val seconds = reconnectPolicy.nextRetrySeconds()
        stopRetryButton.visibility = View.VISIBLE
        setPickerMessage("电脑暂时无法连接，" + seconds + " 秒后自动重试")
        retryTask = Runnable {
            retryTask = null
            reconnectLastReceiver()
        }.also { handler.postDelayed(it, seconds * 1000L) }
    }

    private fun probeReceiver(remoteURL: String, expectedID: String = ""): Receiver? {
        return try {
            val base = URL(remoteURL)
            val api = URL(base.protocol, base.host, base.port.takeIf { it > 0 } ?: 4545, "/api/bootstrap")
            val connection = api.openConnection() as HttpURLConnection
            try {
                connection.run {
                    connectTimeout = 1400
                    readTimeout = 1400
                    requestMethod = "GET"
                    useCaches = false
                    instanceFollowRedirects = false
                    if (responseCode !in 200..299) return null
                    val body = inputStream.bufferedReader().use { it.readText() }
                    val bootstrap = JSONObject(body)
                    val id = (bootstrap.opt("hostId") as? String)?.trim() ?: return null
                    if (!ReceiverReconnectPolicy.accepts(expectedID, id)) return null
                    Receiver(id, id, bootstrap.optString("deviceName", "CAATV"),
                        base.host, base.port.takeIf { it > 0 } ?: 4545, remoteURL)
                }
            } finally { connection.disconnect() }
        } catch (_: Exception) {
            null
        }
    }

    private fun showPicker(allowAutoConnect: Boolean) {
        cancelReconnect()
        selectedTarget = null
        stopMotionSensor(preserveRequest = !allowAutoConnect)
        allowDiscoveryAutoConnect = allowAutoConnect
        returnButton.visibility = if (currentURL.isEmpty()) View.GONE else View.VISIBLE
        stopRetryButton.visibility = View.GONE
        setPickerMessage("")
        picker.visibility = View.VISIBLE
        webView.visibility = View.GONE
        if (foreground) {
            if (allowAutoConnect) discovery.refresh() else discovery.start()
        }
        renderReceivers()
    }

    private fun returnToRemote() {
        cancelReconnect()
        selectedTarget = null
        allowDiscoveryAutoConnect = false
        picker.visibility = View.GONE
        webView.visibility = View.VISIBLE
        if (motionSensorRequested) startMotionSensor()
    }

    private fun normalizeManualURL(raw: String): String? {
        var value = raw.trim()
        if (value.isEmpty()) return null
        if (!value.startsWith("http://") && !value.startsWith("https://")) {
            value = "http://" + value
        }
        val parsed = Uri.parse(value)
        if (parsed.host.isNullOrBlank()) return null
        val scheme = parsed.scheme ?: "http"
        val port = if (parsed.port > 0) parsed.port else 4545
        return scheme + "://" + parsed.host + ":" + port + "/remote"
    }

    private fun ensureRemotePath(raw: String): String {
        val parsed = Uri.parse(raw)
        if (parsed.path.isNullOrBlank() || parsed.path == "/") {
            return parsed.buildUpon().path("/remote").build().toString()
        }
        return raw
    }

    private fun requestLocalNetworkIfNeeded() {
        if (Build.VERSION.SDK_INT >= 37 &&
            checkSelfPermission(LOCAL_NETWORK_PERMISSION) != PackageManager.PERMISSION_GRANTED
        ) {
            requestPermissions(arrayOf(LOCAL_NETWORK_PERMISSION), LOCAL_NETWORK_REQUEST)
        }
    }

    override fun onRequestPermissionsResult(
        requestCode: Int,
        permissions: Array<out String>,
        grantResults: IntArray,
    ) {
        super.onRequestPermissionsResult(requestCode, permissions, grantResults)
        if (requestCode == LOCAL_NETWORK_REQUEST) {
            if (grantResults.firstOrNull() == PackageManager.PERMISSION_GRANTED) {
                if (foreground) discovery.refresh()
            } else {
                status.text = "未允许本地网络；可在系统设置开启，或尝试手动地址"
            }
        }
    }

    override fun onActivityResult(requestCode: Int, resultCode: Int, data: Intent?) {
        if (requestCode == FILE_CHOOSER_REQUEST) {
            val result = if (resultCode == RESULT_OK) {
                data?.clipData?.let { clip ->
                    Array(clip.itemCount) { index -> clip.getItemAt(index).uri }
                } ?: WebChromeClient.FileChooserParams.parseResult(resultCode, data)
            } else null
            fileCallback?.onReceiveValue(result)
            fileCallback = null
            return
        }
        super.onActivityResult(requestCode, resultCode, data)
    }

    @Deprecated("Deprecated in Java")
    override fun onBackPressed() {
        when {
            picker.visibility == View.VISIBLE && currentURL.isNotEmpty() -> returnToRemote()
            webView.visibility == View.VISIBLE && webView.canGoBack() -> webView.goBack()
            webView.visibility == View.VISIBLE -> showPicker(allowAutoConnect = false)
            stopRetryButton.visibility == View.VISIBLE -> showPicker(false)
            else -> super.onBackPressed()
        }
    }

    inner class NativeBridge {
        private val sourceGeneration = webGeneration

        @JavascriptInterface
        fun openDevicePicker() {
            runOnUiThread {
                if (sourceGeneration == webGeneration && webView.visibility == View.VISIBLE) {
                    showPicker(allowAutoConnect = false)
                }
            }
        }

        @JavascriptInterface
        fun openLocalNetworkSettings() {
            runOnUiThread {
                startActivity(Intent(Settings.ACTION_APPLICATION_DETAILS_SETTINGS).apply {
                    data = Uri.parse("package:" + packageName)
                })
            }
        }

        @JavascriptInterface
        fun configureMediaSession(rawConfiguration: String) {
            if (rawConfiguration.length > 4096) return
            runOnUiThread {
                val configuration = trustedMediaConfiguration(rawConfiguration) ?: return@runOnUiThread
                MediaControlService.configure(this@MainActivity, configuration.first, configuration.second)
            }
        }

        @JavascriptInterface
        fun clearMediaSession() {
            runOnUiThread { MediaControlService.clear(this@MainActivity) }
        }

        @JavascriptInterface
        fun setMotionSensorEnabled(enabled: Boolean): Boolean {
            if (!trustedMotionOrigin()) return false
            motionSensorRequested = enabled
            return if (enabled) startMotionSensor() else {
                stopMotionSensor(preserveRequest = false)
                true
            }
        }
    }

    private fun startMotionSensor(): Boolean {
        if (!trustedMotionOrigin()) return false
        val sensor = accelerometer ?: return false
        lastMotionDispatchNanos = 0L
        return sensorManager.registerListener(
            motionSensorListener,
            sensor,
            SensorManager.SENSOR_DELAY_GAME,
        )
    }

    private fun stopMotionSensor(preserveRequest: Boolean) {
        sensorManager.unregisterListener(motionSensorListener)
        lastMotionDispatchNanos = 0L
        if (!preserveRequest) motionSensorRequested = false
    }

    private fun dispatchMotionSample(x: Float, y: Float, z: Float) {
        if (!x.isFinite() || !y.isFinite() || !z.isFinite()) return
        val payload = JSONObject()
            .put("x", x.toDouble())
            .put("y", y.toDouble())
            .put("z", z.toDouble())
            .toString()
        runOnUiThread {
            if (!motionSensorRequested || webView.visibility != View.VISIBLE || !trustedMotionOrigin()) return@runOnUiThread
            webView.evaluateJavascript(
                "window.CAATVNativeMotion && window.CAATVNativeMotion($payload)",
                null,
            )
        }
    }

    private fun trustedMotionOrigin(): Boolean {
        if (currentURL.isBlank() || loadedPageURL.isBlank()) return false
        return try {
            sameOrigin(Uri.parse(currentURL), Uri.parse(loadedPageURL))
        } catch (_: Exception) {
            false
        }
    }

    private fun trustedMediaConfiguration(rawConfiguration: String): Pair<String, String>? {
        if (currentURL.isBlank() || webView.url.isNullOrBlank()) return null
        return try {
            val payload = JSONObject(rawConfiguration)
            val origin = Uri.parse(payload.optString("origin").trim())
            val connected = Uri.parse(currentURL)
            val loaded = Uri.parse(webView.url)
            val token = payload.optString("token").trim()
            val scheme = origin.scheme?.lowercase()
            if ((scheme != "http" && scheme != "https") || origin.host.isNullOrBlank() || token.isBlank() || token.length > 512) return null
            if (!sameOrigin(origin, connected) || !sameOrigin(origin, loaded)) return null
            val normalizedOrigin = "$scheme://${origin.host}:${effectivePort(origin)}"
            normalizedOrigin to token
        } catch (_: Exception) {
            null
        }
    }

    private fun sameOrigin(left: Uri, right: Uri): Boolean {
        return left.scheme.equals(right.scheme, ignoreCase = true) &&
            left.host.equals(right.host, ignoreCase = true) &&
            effectivePort(left) == effectivePort(right)
    }

    private fun effectivePort(uri: Uri): Int {
        if (uri.port > 0) return uri.port
        return if (uri.scheme.equals("https", ignoreCase = true)) 443 else 80
    }

    private fun makeButton(label: String, primary: Boolean, action: () -> Unit): Button {
        return Button(this).apply {
            text = label
            isAllCaps = false
            setTextColor(if (primary) PRIMARY_INK else TEXT)
            background = RippleDrawable(
                ColorStateList.valueOf(0x33FFFFFF),
                rounded(if (primary) PRIMARY else SURFACE, 11, if (primary) null else BORDER),
                null,
            )
            minHeight = dp(48)
            setOnClickListener { action() }
        }
    }

    private fun rounded(color: Int, radiusDP: Int, strokeColor: Int? = null): GradientDrawable {
        return GradientDrawable().apply {
            shape = GradientDrawable.RECTANGLE
            setColor(color)
            cornerRadius = dp(radiusDP).toFloat()
            strokeColor?.let { setStroke(dp(1), it) }
        }
    }

    private fun dp(value: Int): Int = (value * resources.displayMetrics.density).toInt()
}
