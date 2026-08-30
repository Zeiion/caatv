package com.zeiion.caatv.mobile

import android.annotation.SuppressLint
import android.app.Notification
import android.app.NotificationChannel
import android.app.NotificationManager
import android.app.PendingIntent
import android.app.Service
import android.content.Context
import android.content.Intent
import android.content.pm.PackageManager
import android.graphics.Color
import android.media.MediaMetadata
import android.media.session.MediaSession
import android.media.session.PlaybackState
import android.os.Build
import android.os.Handler
import android.os.IBinder
import android.os.Looper
import org.json.JSONObject
import java.net.HttpURLConnection
import java.net.URL
import java.util.concurrent.Executors

class MediaControlService : Service() {
    companion object {
        private const val ACTION_CONFIGURE = "com.zeiion.caatv.mobile.MEDIA_CONFIGURE"
        private const val ACTION_COMMAND = "com.zeiion.caatv.mobile.MEDIA_COMMAND"
        private const val EXTRA_ORIGIN = "origin"
        private const val EXTRA_TOKEN = "token"
        private const val EXTRA_COMMAND = "command"
        private const val EXTRA_POSITION = "position"
        private const val CHANNEL_ID = "caatv_remote_playback"
        private const val NOTIFICATION_ID = 4545
        private const val POLL_INTERVAL_MS = 3500L

        fun configure(context: Context, origin: String, token: String) {
            val intent = Intent(context, MediaControlService::class.java).apply {
                action = ACTION_CONFIGURE
                putExtra(EXTRA_ORIGIN, origin)
                putExtra(EXTRA_TOKEN, token)
            }
            if (Build.VERSION.SDK_INT >= Build.VERSION_CODES.O) {
                context.startForegroundService(intent)
            } else {
                context.startService(intent)
            }
        }

        fun clear(context: Context) {
            context.stopService(Intent(context, MediaControlService::class.java))
        }
    }

    private data class RemoteMediaState(
        val active: Boolean,
        val kind: String = "",
        val targetId: String = "",
        val title: String = "",
        val subtitle: String = "",
        val status: String = "",
        val playing: Boolean = false,
        val positionSeconds: Double = 0.0,
        val durationSeconds: Double = 0.0,
        val playbackRate: Double = 1.0,
        val canPlay: Boolean = false,
        val canPause: Boolean = false,
        val canNext: Boolean = false,
        val canPrevious: Boolean = false,
        val canSeek: Boolean = false,
    )

    private lateinit var mediaSession: MediaSession
    private val mainHandler = Handler(Looper.getMainLooper())
    private val networkExecutor = Executors.newSingleThreadExecutor()
    private var origin = ""
    private var token = ""
    private var remoteState: RemoteMediaState? = null
    private var fetchInFlight = false
    private val poll = Runnable { fetchRemoteState() }

    override fun onCreate() {
        super.onCreate()
        createNotificationChannel()
        mediaSession = MediaSession(this, "CAATV remote playback").apply {
            setFlags(MediaSession.FLAG_HANDLES_MEDIA_BUTTONS or MediaSession.FLAG_HANDLES_TRANSPORT_CONTROLS)
            setCallback(object : MediaSession.Callback() {
                override fun onPlay() = sendCommand("play")
                override fun onPause() = sendCommand("pause")
                override fun onSkipToNext() = sendCommand("next")
                override fun onSkipToPrevious() = sendCommand("previous")
                override fun onSeekTo(pos: Long) = sendCommand("seek", pos.coerceAtLeast(0) / 1000.0)
                override fun onFastForward() {
                    val state = remoteState ?: return
                    sendCommand("seek", (state.positionSeconds + 10).coerceAtMost(state.durationSeconds))
                }
                override fun onRewind() {
                    val state = remoteState ?: return
                    sendCommand("seek", (state.positionSeconds - 10).coerceAtLeast(0.0))
                }
            })
            setSessionActivity(contentIntent())
        }
    }

    override fun onStartCommand(intent: Intent?, flags: Int, startId: Int): Int {
        when (intent?.action) {
            ACTION_CONFIGURE -> {
                val nextOrigin = intent.getStringExtra(EXTRA_ORIGIN).orEmpty().trimEnd('/')
                val nextToken = intent.getStringExtra(EXTRA_TOKEN).orEmpty()
                if (!trustedOrigin(nextOrigin) || nextToken.isBlank() || nextToken.length > 512) {
                    stopSelf()
                    return START_NOT_STICKY
                }
                origin = nextOrigin
                token = nextToken
                startForeground(NOTIFICATION_ID, loadingNotification())
                fetchRemoteState()
            }
            ACTION_COMMAND -> sendCommand(
                intent.getStringExtra(EXTRA_COMMAND).orEmpty(),
                intent.getDoubleExtra(EXTRA_POSITION, Double.NaN),
            )
        }
        return START_NOT_STICKY
    }

    override fun onBind(intent: Intent?): IBinder? = null

    override fun onDestroy() {
        mainHandler.removeCallbacksAndMessages(null)
        networkExecutor.shutdownNow()
        mediaSession.isActive = false
        mediaSession.release()
        stopForeground(STOP_FOREGROUND_REMOVE)
        super.onDestroy()
    }

    private fun fetchRemoteState() {
        if (fetchInFlight || origin.isBlank() || token.isBlank()) return
        fetchInFlight = true
        networkExecutor.execute {
            val state = requestState()
            mainHandler.post {
                fetchInFlight = false
                if (state == null) {
                    if (remoteState == null) {
                        clearAndStop()
                    } else {
                        schedulePoll()
                    }
                    return@post
                }
                if (!state.active) {
                    clearAndStop()
                    return@post
                }
                applyState(state)
                schedulePoll()
            }
        }
    }

    private fun requestState(): RemoteMediaState? {
        return try {
            val connection = (URL("$origin/api/mobile/media").openConnection() as HttpURLConnection).apply {
                requestMethod = "GET"
                connectTimeout = 2500
                readTimeout = 3000
                useCaches = false
                setRequestProperty("Accept", "application/json")
                setRequestProperty("X-CAATV-Token", token)
                setRequestProperty("X-CAATV-Client", "mobile-native")
            }
            val status = connection.responseCode
            val text = (if (status in 200..299) connection.inputStream else connection.errorStream)
                ?.bufferedReader()?.use { it.readText() }.orEmpty()
            connection.disconnect()
            when {
                status == 401 || status == 403 -> RemoteMediaState(active = false)
                status !in 200..299 -> null
                else -> decodeState(JSONObject(text))
            }
        } catch (_: Exception) {
            null
        }
    }

    private fun decodeState(json: JSONObject): RemoteMediaState {
        return RemoteMediaState(
            active = json.optBoolean("active"),
            kind = json.optString("kind"),
            targetId = json.optString("targetId"),
            title = json.optString("title"),
            subtitle = json.optString("subtitle"),
            status = json.optString("status"),
            playing = json.optBoolean("playing"),
            positionSeconds = json.optDouble("positionSeconds", 0.0).coerceAtLeast(0.0),
            durationSeconds = json.optDouble("durationSeconds", 0.0).coerceAtLeast(0.0),
            playbackRate = json.optDouble("playbackRate", 1.0).takeIf { it > 0 } ?: 1.0,
            canPlay = json.optBoolean("canPlay"),
            canPause = json.optBoolean("canPause"),
            canNext = json.optBoolean("canNext"),
            canPrevious = json.optBoolean("canPrevious"),
            canSeek = json.optBoolean("canSeek"),
        )
    }

    private fun applyState(state: RemoteMediaState) {
        remoteState = state
        val metadata = MediaMetadata.Builder()
            .putString(MediaMetadata.METADATA_KEY_TITLE, state.title.ifBlank { "正在播放" })
            .putString(MediaMetadata.METADATA_KEY_ARTIST, state.subtitle.ifBlank { "CAATV Desktop" })
        if (state.durationSeconds > 0) {
            metadata.putLong(MediaMetadata.METADATA_KEY_DURATION, (state.durationSeconds * 1000).toLong())
        }
        mediaSession.setMetadata(metadata.build())
        mediaSession.setPlaybackState(playbackState(state))
        mediaSession.isActive = true
        startForeground(NOTIFICATION_ID, mediaNotification(state))
    }

    private fun playbackState(state: RemoteMediaState): PlaybackState {
        var actions = 0L
        if (state.canPlay) actions = actions or PlaybackState.ACTION_PLAY
        if (state.canPause) actions = actions or PlaybackState.ACTION_PAUSE
        if (state.canNext) actions = actions or PlaybackState.ACTION_SKIP_TO_NEXT
        if (state.canPrevious) actions = actions or PlaybackState.ACTION_SKIP_TO_PREVIOUS
        if (state.canSeek) {
            actions = actions or PlaybackState.ACTION_SEEK_TO or PlaybackState.ACTION_FAST_FORWARD or PlaybackState.ACTION_REWIND
        }
        val playbackState = when {
            state.status == "loading" || state.status == "waiting" -> PlaybackState.STATE_BUFFERING
            state.playing -> PlaybackState.STATE_PLAYING
            else -> PlaybackState.STATE_PAUSED
        }
        return PlaybackState.Builder()
            .setActions(actions)
            .setState(
                playbackState,
                (state.positionSeconds * 1000).toLong(),
                if (state.playing) state.playbackRate.toFloat() else 0f,
            )
            .build()
    }

    private fun sendCommand(command: String, positionSeconds: Double = Double.NaN) {
        val state = remoteState ?: return
        val supported = when (command) {
            "play" -> state.canPlay
            "pause" -> state.canPause
            "next" -> state.canNext
            "previous" -> state.canPrevious
            "seek" -> state.canSeek && positionSeconds.isFinite()
            else -> false
        }
        if (!supported) return
        val optimistic = when (command) {
            "play" -> state.copy(playing = true, status = "playing", canPlay = false, canPause = true)
            "pause" -> state.copy(playing = false, status = "paused", canPlay = true, canPause = false)
            "seek" -> state.copy(positionSeconds = positionSeconds.coerceIn(0.0, state.durationSeconds))
            else -> state
        }
        applyState(optimistic)
        networkExecutor.execute {
            postCommand(state, command, positionSeconds)
            mainHandler.postDelayed({ fetchRemoteState() }, 350)
        }
    }

    private fun postCommand(state: RemoteMediaState, command: String, positionSeconds: Double): Boolean {
        return try {
            val body = JSONObject()
                .put("action", command)
                .put("kind", state.kind)
                .put("targetId", state.targetId)
            if (command == "seek") body.put("positionSeconds", positionSeconds)
            val bytes = body.toString().toByteArray(Charsets.UTF_8)
            val connection = (URL("$origin/api/mobile/media").openConnection() as HttpURLConnection).apply {
                requestMethod = "POST"
                connectTimeout = 2500
                readTimeout = 4000
                doOutput = true
                useCaches = false
                setFixedLengthStreamingMode(bytes.size)
                setRequestProperty("Content-Type", "application/json")
                setRequestProperty("Accept", "application/json")
                setRequestProperty("X-CAATV-Token", token)
                setRequestProperty("X-CAATV-Client", "mobile-native")
            }
            connection.outputStream.use { it.write(bytes) }
            val ok = connection.responseCode in 200..299
            (if (ok) connection.inputStream else connection.errorStream)?.close()
            connection.disconnect()
            ok
        } catch (_: Exception) {
            false
        }
    }

    private fun mediaNotification(state: RemoteMediaState): Notification {
        val builder = Notification.Builder(this, CHANNEL_ID)
            .setSmallIcon(R.drawable.ic_caatv_notification)
            .setContentTitle(state.title.ifBlank { "正在播放" })
            .setContentText(state.subtitle.ifBlank { "CAATV Desktop" })
            .setContentIntent(contentIntent())
            .setCategory(Notification.CATEGORY_TRANSPORT)
            .setVisibility(Notification.VISIBILITY_PUBLIC)
            .setColor(0xFF32D583.toInt())
            .setColorized(false)
            .setOnlyAlertOnce(true)
            .setOngoing(state.playing)

        val compact = mutableListOf<Int>()
        var actionIndex = 0
        if (state.canPrevious) {
            compact += actionIndex
            builder.addAction(notificationAction(android.R.drawable.ic_media_previous, "上一项", "previous", 1))
            actionIndex += 1
        }
        if (state.canPlay || state.canPause) {
            compact += actionIndex
            builder.addAction(notificationAction(
                if (state.canPause) android.R.drawable.ic_media_pause else android.R.drawable.ic_media_play,
                if (state.canPause) "暂停" else "播放",
                if (state.canPause) "pause" else "play",
                2,
            ))
            actionIndex += 1
        }
        if (state.canNext) {
            compact += actionIndex
            builder.addAction(notificationAction(android.R.drawable.ic_media_next, "下一项", "next", 3))
        }

        val style = Notification.MediaStyle()
            .setMediaSession(mediaSession.sessionToken)
            .setShowActionsInCompactView(*compact.take(3).toIntArray())
        applyRemotePlaybackInfoIfPermitted(style)
        return builder.setStyle(style).build()
    }

    @SuppressLint("MissingPermission")
    private fun applyRemotePlaybackInfoIfPermitted(style: Notification.MediaStyle) {
        if (
            Build.VERSION.SDK_INT < 34 ||
            checkSelfPermission(android.Manifest.permission.MEDIA_CONTENT_CONTROL) != PackageManager.PERMISSION_GRANTED
        ) {
            return
        }
        try {
            style.setRemotePlaybackInfo("CAATV Desktop", R.drawable.ic_caatv_notification, contentIntent())
        } catch (_: SecurityException) {
            // The notification remains a normal MediaStyle controller if a device revokes the privileged permission.
        }
    }

    private fun loadingNotification(): Notification {
        return Notification.Builder(this, CHANNEL_ID)
            .setSmallIcon(R.drawable.ic_caatv_notification)
            .setContentTitle("正在同步当前播放")
            .setContentText("CAATV Desktop")
            .setContentIntent(contentIntent())
            .setCategory(Notification.CATEGORY_TRANSPORT)
            .setVisibility(Notification.VISIBILITY_PRIVATE)
            .setColor(0xFF32D583.toInt())
            .setOnlyAlertOnce(true)
            .build()
    }

    private fun notificationAction(icon: Int, label: String, command: String, requestCode: Int): Notification.Action {
        val intent = Intent(this, MediaControlService::class.java).apply {
            action = ACTION_COMMAND
            putExtra(EXTRA_COMMAND, command)
        }
        val pending = PendingIntent.getService(
            this,
            requestCode,
            intent,
            PendingIntent.FLAG_UPDATE_CURRENT or PendingIntent.FLAG_IMMUTABLE,
        )
        return Notification.Action.Builder(icon, label, pending).build()
    }

    private fun contentIntent(): PendingIntent {
        return PendingIntent.getActivity(
            this,
            0,
            Intent(this, MainActivity::class.java).addFlags(Intent.FLAG_ACTIVITY_SINGLE_TOP),
            PendingIntent.FLAG_UPDATE_CURRENT or PendingIntent.FLAG_IMMUTABLE,
        )
    }

    private fun createNotificationChannel() {
        val manager = getSystemService(NotificationManager::class.java)
        manager.createNotificationChannel(NotificationChannel(
            CHANNEL_ID,
            "电脑当前播放",
            NotificationManager.IMPORTANCE_LOW,
        ).apply {
            description = "在通知栏、锁屏和耳机按键控制 CAATV 电脑播放"
            setSound(null, null)
            enableVibration(false)
            lightColor = Color.GREEN
        })
    }

    private fun schedulePoll() {
        mainHandler.removeCallbacks(poll)
        mainHandler.postDelayed(poll, POLL_INTERVAL_MS)
    }

    private fun clearAndStop() {
        remoteState = null
        mediaSession.isActive = false
        stopForeground(STOP_FOREGROUND_REMOVE)
        stopSelf()
    }

    private fun trustedOrigin(value: String): Boolean {
        return try {
            val url = URL(value)
            (url.protocol == "http" || url.protocol == "https") && url.host.isNotBlank() && url.path.isBlank()
        } catch (_: Exception) {
            false
        }
    }
}
