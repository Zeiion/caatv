import Foundation

final class ReceiverReconnectPolicy {
    private var revision: UInt64 = 0

    private var probing = false
    private var retrySeconds = 2

    func beginProbe() -> UInt64? {
        guard !probing else { return nil }
        revision &+= 1
        probing = true
        return revision
    }

    func finishProbe(_ attempt: UInt64) -> Bool {
        guard probing, isCurrent(attempt) else { return false }
        probing = false
        return true
    }

    func nextRetrySeconds() -> Int {
        let delay = retrySeconds
        retrySeconds = min(delay * 2, 30)
        return delay
    }

    func resetDelay() { retrySeconds = 2 }

    func invalidate() {
        revision &+= 1
        probing = false
    }

    func isCurrent(_ attempt: UInt64) -> Bool { attempt == revision }

    static func accepts(expectedID: String, actualID: String) -> Bool {
        !actualID.trimmingCharacters(in: .whitespacesAndNewlines).isEmpty && (expectedID.isEmpty || expectedID.hasPrefix("http://") ||
            expectedID.hasPrefix("https://") || expectedID == actualID)
    }

    static func shouldReconnect(
        expectedID: String, currentURL: URL?, allowAutomatic: Bool,
        candidateID: String, candidateURL: URL
    ) -> Bool {
        guard !expectedID.isEmpty, expectedID == candidateID else { return false }
        if let currentURL { return currentURL != candidateURL }
        return allowAutomatic
    }
}
