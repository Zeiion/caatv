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
        let cachedAddress = state.beginAttempt()
        let discoveredAddress = state.beginAttempt()
        precondition(!state.isCurrent(cachedAddress) && state.isCurrent(discoveredAddress))
        state.invalidate()
        precondition(!state.isCurrent(discoveredAddress))
        print("PASS iOS reconnect: DHCP address change, host identity, manual picker and stale probes")
    }
}
