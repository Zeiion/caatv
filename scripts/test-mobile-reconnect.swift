import Foundation

@main
struct MobileReconnectTests {
    static func main() {
        let old = URL(string: "http://192.168.1.9:4545/remote")!
        let new = URL(string: "http://192.168.1.42:4545/remote")!
        precondition(ReceiverReconnectPolicy.shouldReconnect(expectedID: "pc", currentURL: old,
            allowAutomatic: false, candidateID: "pc", candidateURL: new))
        precondition(!ReceiverReconnectPolicy.shouldReconnect(expectedID: "pc", currentURL: old,
            allowAutomatic: false, candidateID: "another-pc", candidateURL: new))
        precondition(!ReceiverReconnectPolicy.shouldReconnect(expectedID: "pc", currentURL: nil,
            allowAutomatic: false, candidateID: "pc", candidateURL: new))
        precondition(ReceiverReconnectPolicy.shouldReconnect(expectedID: "pc", currentURL: nil,
            allowAutomatic: true, candidateID: "pc", candidateURL: new))
        precondition(!ReceiverReconnectPolicy.accepts(expectedID: "pc", actualID: "another-pc"))
        precondition(!ReceiverReconnectPolicy.accepts(expectedID: "pc", actualID: ""))
        precondition(ReceiverReconnectPolicy.accepts(expectedID: old.absoluteString, actualID: "pc"))
        let state = ReceiverReconnectPolicy()
        let cachedAddress = state.beginProbe()!
        state.invalidate()
        let discoveredAddress = state.beginProbe()!
        precondition(!state.isCurrent(cachedAddress) && state.isCurrent(discoveredAddress))
        state.invalidate()
        precondition(!state.isCurrent(discoveredAddress))
        let first = state.beginProbe()!
        precondition(state.beginProbe() == nil)
        state.invalidate()
        let afterSelection = state.beginProbe()!
        precondition(!state.finishProbe(first) && state.beginProbe() == nil)
        precondition(state.finishProbe(afterSelection) && !state.finishProbe(afterSelection))
        let delays = (0..<8).map { _ in state.nextRetrySeconds() }
        precondition(delays == [2, 4, 8, 16, 30, 30, 30, 30])
        state.resetDelay()
        precondition(state.nextRetrySeconds() == 2)
        print("PASS iOS reconnect: DHCP address change, host identity, manual picker, single flight, stale probes and capped backoff")
    }
}
