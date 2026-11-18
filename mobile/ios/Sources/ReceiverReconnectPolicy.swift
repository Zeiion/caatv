import Foundation

final class ReceiverReconnectPolicy {
    private var revision: UInt64 = 0

    func beginAttempt() -> UInt64 {
        revision &+= 1
        return revision
    }

    func invalidate() { revision &+= 1 }
    func isCurrent(_ attempt: UInt64) -> Bool { attempt == revision }

    static func accepts(expectedID: String, actualID: String) -> Bool {
        !actualID.isEmpty && (expectedID.isEmpty || expectedID.hasPrefix("http://") ||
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
