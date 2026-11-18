package com.zeiion.caatv.mobile

internal class ReceiverReconnectPolicy {
    private var revision = 0L

    fun beginAttempt(): Long = ++revision
    fun invalidate() { revision++ }
    fun isCurrent(attempt: Long): Boolean = attempt == revision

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
