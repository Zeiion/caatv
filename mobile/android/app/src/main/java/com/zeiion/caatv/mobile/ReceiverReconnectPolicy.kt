package com.zeiion.caatv.mobile

internal class ReceiverReconnectPolicy {
    @Volatile private var revision = 0L

    private var probing = false
    private var retrySeconds = 2

    fun beginProbe(): Long? {
        if (probing) return null
        probing = true
        return ++revision
    }

    fun finishProbe(attempt: Long): Boolean {
        if (!probing || !isCurrent(attempt)) return false
        probing = false
        return true
    }

    fun invalidate() {
        revision++
        probing = false
    }

    fun isCurrent(attempt: Long): Boolean = attempt == revision

    fun nextRetrySeconds(): Int {
        val delay = retrySeconds
        retrySeconds = (delay * 2).coerceAtMost(30)
        return delay
    }

    fun resetDelay() { retrySeconds = 2 }

    companion object {
        fun accepts(expectedID: String, actualID: String): Boolean =
            actualID.isNotBlank() && (expectedID.isBlank() ||
                expectedID.startsWith("http://") || expectedID.startsWith("https://") ||
                expectedID == actualID)

        fun shouldReconnect(
            expectedID: String, currentURL: String, allowAutomatic: Boolean,
            candidateID: String, candidateURL: String,
        ): Boolean = expectedID.isNotBlank() && candidateID == expectedID &&
            if (currentURL.isEmpty()) allowAutomatic else candidateURL != currentURL
    }
}
