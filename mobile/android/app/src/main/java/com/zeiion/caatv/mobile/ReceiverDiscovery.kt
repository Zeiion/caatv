package com.zeiion.caatv.mobile

import android.content.Context
import android.net.nsd.NsdManager
import android.net.nsd.NsdServiceInfo
import android.net.wifi.WifiManager
import android.os.Build
import android.os.Handler
import android.os.Looper
import java.net.Inet4Address
import java.net.InetAddress
import java.nio.charset.StandardCharsets
import java.util.ArrayDeque

data class Receiver(
    val id: String,
    val serviceName: String,
    val name: String,
    val host: String,
    val port: Int,
    val remoteURL: String,
)

class ReceiverDiscovery(
    context: Context,
    private val callback: Callback,
) {
    interface Callback {
        fun onReceiversChanged(receivers: List<Receiver>)
        fun onDiscoveryStatus(message: String)
    }

    companion object {
        const val SERVICE_TYPE = "_caatv._tcp."
    }

    private val appContext = context.applicationContext
    private val nsdManager = appContext.getSystemService(Context.NSD_SERVICE) as NsdManager
    private val wifiManager = appContext.getSystemService(Context.WIFI_SERVICE) as WifiManager
    private val mainHandler = Handler(Looper.getMainLooper())
    private val receivers = linkedMapOf<String, Receiver>()
    private val pendingResolve = ArrayDeque<NsdServiceInfo>()
    private var resolving = false
    private var started = false
    private var multicastLock: WifiManager.MulticastLock? = null

    private val discoveryListener = object : NsdManager.DiscoveryListener {
        override fun onDiscoveryStarted(serviceType: String) {
            postStatus("正在自动发现同一 Wi-Fi 下的电脑…")
        }

        override fun onServiceFound(serviceInfo: NsdServiceInfo) {
            if (!serviceInfo.serviceType.startsWith("_caatv._tcp")) return
            mainHandler.post {
                if (pendingResolve.none { it.serviceName == serviceInfo.serviceName }) {
                    pendingResolve.add(serviceInfo)
                }
                resolveNext()
            }
        }

        override fun onServiceLost(serviceInfo: NsdServiceInfo) {
            mainHandler.post {
                val removed = receivers.entries.removeAll {
                    it.value.serviceName == serviceInfo.serviceName
                }
                if (removed) publish()
            }
        }

        override fun onDiscoveryStopped(serviceType: String) {
            postStatus("自动发现已暂停")
        }

        override fun onStartDiscoveryFailed(serviceType: String, errorCode: Int) {
            started = false
            postStatus("自动发现启动失败（" + errorCode + "），可使用手动地址")
        }

        override fun onStopDiscoveryFailed(serviceType: String, errorCode: Int) {
            postStatus("停止自动发现失败（" + errorCode + "）")
        }
    }

    fun start() {
        if (started) return
        started = true
        acquireMulticast()
        try {
            nsdManager.discoverServices(
                SERVICE_TYPE,
                NsdManager.PROTOCOL_DNS_SD,
                discoveryListener,
            )
        } catch (error: Exception) {
            started = false
            postStatus("自动发现不可用：" + (error.message ?: error.javaClass.simpleName))
        }
    }

    fun stop() {
        if (started) {
            try {
                nsdManager.stopServiceDiscovery(discoveryListener)
            } catch (_: Exception) {
            }
        }
        started = false
        pendingResolve.clear()
        resolving = false
        multicastLock?.let {
            if (it.isHeld) it.release()
        }
        multicastLock = null
    }

    fun refresh() {
        stop()
        receivers.clear()
        publish()
        mainHandler.postDelayed({ start() }, 200)
    }

    private fun resolveNext() {
        if (resolving || pendingResolve.isEmpty()) return
        val candidate = pendingResolve.removeFirst()
        resolving = true
        try {
            @Suppress("DEPRECATION")
            nsdManager.resolveService(candidate, object : NsdManager.ResolveListener {
                override fun onResolveFailed(serviceInfo: NsdServiceInfo, errorCode: Int) {
                    mainHandler.post {
                        resolving = false
                        resolveNext()
                    }
                }

                override fun onServiceResolved(serviceInfo: NsdServiceInfo) {
                    mainHandler.post {
                        consume(serviceInfo)
                        resolving = false
                        resolveNext()
                    }
                }
            })
        } catch (_: Exception) {
            resolving = false
            resolveNext()
        }
    }

    private fun consume(serviceInfo: NsdServiceInfo) {
        val attributes = serviceInfo.attributes.mapValues {
            String(it.value, StandardCharsets.UTF_8)
        }
        if (attributes["proto"]?.lowercase() !in listOf(null, "", "caatv")) return

        val address = bestAddress(serviceInfo) ?: return
        val port = serviceInfo.port.takeIf { it > 0 } ?: 4545
        // Use the address resolved from this Bonjour answer. The advertised URL may
        // belong to another NIC (VPN, Ethernet, etc.) and be unreachable from the phone.
        val remoteURL = buildURL(address, port, attributes["path"] ?: "/remote")
        val id = attributes["id"]?.trim().takeUnless { it.isNullOrEmpty() }
            ?: serviceInfo.serviceName
        val name = attributes["device"]?.trim().takeUnless { it.isNullOrEmpty() }
            ?: serviceInfo.serviceName

        receivers[id] = Receiver(
            id = id,
            serviceName = serviceInfo.serviceName,
            name = name,
            host = address.hostAddress ?: serviceInfo.host?.hostName.orEmpty(),
            port = port,
            remoteURL = remoteURL,
        )
        publish()
        postStatus("发现 " + receivers.size + " 台 CAATV 电脑")
    }

    @Suppress("DEPRECATION")
    private fun bestAddress(serviceInfo: NsdServiceInfo): InetAddress? {
        val addresses = if (Build.VERSION.SDK_INT >= 34) {
            serviceInfo.hostAddresses
        } else {
            listOfNotNull(serviceInfo.host)
        }
        return addresses.firstOrNull { it is Inet4Address && it.isSiteLocalAddress }
            ?: addresses.firstOrNull { it is Inet4Address }
            ?: addresses.firstOrNull()
            ?: serviceInfo.host
    }

    private fun buildURL(address: InetAddress, port: Int, path: String): String {
        val rawHost = address.hostAddress ?: address.hostName
        val host = if (rawHost.contains(":")) "[" + rawHost.substringBefore("%") + "]" else rawHost
        val normalizedPath = if (path.startsWith("/")) path else "/" + path
        return "http://" + host + ":" + port + normalizedPath
    }

    private fun acquireMulticast() {
        if (multicastLock?.isHeld == true) return
        multicastLock = wifiManager.createMulticastLock("caatv-mdns").apply {
            setReferenceCounted(false)
            acquire()
        }
    }

    private fun publish() {
        val sorted = receivers.values.sortedBy { it.name.lowercase() }
        callback.onReceiversChanged(sorted)
    }

    private fun postStatus(message: String) {
        mainHandler.post { callback.onDiscoveryStatus(message) }
    }
}
