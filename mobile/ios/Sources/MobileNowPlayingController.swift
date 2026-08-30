import Combine
import Foundation
import MediaPlayer
import UIKit

@MainActor
final class MobileNowPlayingController: ObservableObject {
    private struct Configuration: Decodable {
        let origin: String
        let token: String
    }

    private struct RemoteMediaState: Decodable {
        var active: Bool
        var kind: String
        var targetId: String
        var title: String
        var subtitle: String
        var status: String
        var playing: Bool
        var positionSeconds: Double
        var durationSeconds: Double
        var playbackRate: Double
        var canPlay: Bool
        var canPause: Bool
        var canNext: Bool
        var canPrevious: Bool
        var canSeek: Bool

        private enum CodingKeys: String, CodingKey {
            case active, kind, targetId, title, subtitle, status, playing
            case positionSeconds, durationSeconds, playbackRate
            case canPlay, canPause, canNext, canPrevious, canSeek
        }

        init(from decoder: Decoder) throws {
            let values = try decoder.container(keyedBy: CodingKeys.self)
            active = try values.decodeIfPresent(Bool.self, forKey: .active) ?? false
            kind = try values.decodeIfPresent(String.self, forKey: .kind) ?? ""
            targetId = try values.decodeIfPresent(String.self, forKey: .targetId) ?? ""
            title = try values.decodeIfPresent(String.self, forKey: .title) ?? ""
            subtitle = try values.decodeIfPresent(String.self, forKey: .subtitle) ?? ""
            status = try values.decodeIfPresent(String.self, forKey: .status) ?? ""
            playing = try values.decodeIfPresent(Bool.self, forKey: .playing) ?? false
            positionSeconds = try values.decodeIfPresent(Double.self, forKey: .positionSeconds) ?? 0
            durationSeconds = try values.decodeIfPresent(Double.self, forKey: .durationSeconds) ?? 0
            playbackRate = try values.decodeIfPresent(Double.self, forKey: .playbackRate) ?? 1
            canPlay = try values.decodeIfPresent(Bool.self, forKey: .canPlay) ?? false
            canPause = try values.decodeIfPresent(Bool.self, forKey: .canPause) ?? false
            canNext = try values.decodeIfPresent(Bool.self, forKey: .canNext) ?? false
            canPrevious = try values.decodeIfPresent(Bool.self, forKey: .canPrevious) ?? false
            canSeek = try values.decodeIfPresent(Bool.self, forKey: .canSeek) ?? false
        }
    }

    private struct ControlBody: Encodable {
        let action: String
        let kind: String
        let targetId: String
        let positionSeconds: Double?
    }

    private var baseURL: URL?
    private var token = ""
    private var state: RemoteMediaState?
    private var commandTargets: [(MPRemoteCommand, Any)] = []
    private var pollTask: Task<Void, Never>?
    private var fetching = false

    init() {
        configureRemoteCommands()
        updateCommandAvailability(nil)
    }

    deinit {
        pollTask?.cancel()
        for (command, target) in commandTargets {
            command.removeTarget(target)
        }
    }

    func configure(_ rawConfiguration: String, pageURL: URL) {
        guard let data = rawConfiguration.data(using: .utf8),
              data.count <= 4096,
              let configuration = try? JSONDecoder().decode(Configuration.self, from: data),
              let origin = URL(string: configuration.origin),
              Self.sameOrigin(origin, pageURL),
              !configuration.token.isEmpty,
              configuration.token.count <= 512 else {
            return
        }
        baseURL = origin
        token = configuration.token
        startPolling()
        fetchState()
    }

    func clear() {
        baseURL = nil
        token = ""
        state = nil
        pollTask?.cancel()
        pollTask = nil
        fetching = false
        MPNowPlayingInfoCenter.default().nowPlayingInfo = nil
        updateCommandAvailability(nil)
        UIApplication.shared.endReceivingRemoteControlEvents()
    }

    private func configureRemoteCommands() {
        let center = MPRemoteCommandCenter.shared()
        register(center.playCommand, action: "play")
        register(center.pauseCommand, action: "pause")
        register(center.nextTrackCommand, action: "next")
        register(center.previousTrackCommand, action: "previous")

        center.skipForwardCommand.preferredIntervals = [10, 30]
        center.skipBackwardCommand.preferredIntervals = [10, 30]
        let forwardTarget = center.skipForwardCommand.addTarget { [weak self] event in
            guard let self, let event = event as? MPSkipIntervalCommandEvent else { return .commandFailed }
            Task { @MainActor in self.send("seek", position: (self.state?.positionSeconds ?? 0) + event.interval) }
            return .success
        }
        commandTargets.append((center.skipForwardCommand, forwardTarget))
        let backwardTarget = center.skipBackwardCommand.addTarget { [weak self] event in
            guard let self, let event = event as? MPSkipIntervalCommandEvent else { return .commandFailed }
            Task { @MainActor in self.send("seek", position: (self.state?.positionSeconds ?? 0) - event.interval) }
            return .success
        }
        commandTargets.append((center.skipBackwardCommand, backwardTarget))
        let positionTarget = center.changePlaybackPositionCommand.addTarget { [weak self] event in
            guard let self, let event = event as? MPChangePlaybackPositionCommandEvent else { return .commandFailed }
            Task { @MainActor in self.send("seek", position: event.positionTime) }
            return .success
        }
        commandTargets.append((center.changePlaybackPositionCommand, positionTarget))
    }

    private func startPolling() {
        guard pollTask == nil else { return }
        pollTask = Task { [weak self] in
            while !Task.isCancelled {
                try? await Task.sleep(nanoseconds: 3_500_000_000)
                guard !Task.isCancelled, let self else { return }
                self.fetchState()
            }
        }
    }

    private func register(_ command: MPRemoteCommand, action: String) {
        let target = command.addTarget { [weak self] _ in
            guard let self else { return .noSuchContent }
            Task { @MainActor in self.send(action) }
            return .success
        }
        commandTargets.append((command, target))
    }

    private func fetchState() {
        guard !fetching, let request = request(method: "GET") else { return }
        fetching = true
        Task {
            defer { fetching = false }
            do {
                let (data, response) = try await URLSession.shared.data(for: request)
                guard let http = response as? HTTPURLResponse else { return }
                if http.statusCode == 401 || http.statusCode == 403 {
                    clear()
                    return
                }
                guard (200...299).contains(http.statusCode),
                      let remote = try? JSONDecoder().decode(RemoteMediaState.self, from: data) else { return }
                if remote.active {
                    apply(remote)
                } else {
                    clear()
                }
            } catch {
                // Keep the last valid session during a brief local-network interruption.
            }
        }
    }

    private func send(_ action: String, position: Double? = nil) {
        guard var current = state, current.active else { return }
        let supported: Bool
        switch action {
        case "play": supported = current.canPlay
        case "pause": supported = current.canPause
        case "next": supported = current.canNext
        case "previous": supported = current.canPrevious
        case "seek": supported = current.canSeek && position?.isFinite == true
        default: supported = false
        }
        guard supported else { return }

        if action == "play" {
            current.playing = true
            current.status = "playing"
            current.canPlay = false
            current.canPause = true
        } else if action == "pause" {
            current.playing = false
            current.status = "paused"
            current.canPlay = true
            current.canPause = false
        } else if action == "seek", let position {
            current.positionSeconds = min(max(0, position), current.durationSeconds)
        }
        apply(current)

        let body = ControlBody(
            action: action,
            kind: current.kind,
            targetId: current.targetId,
            positionSeconds: action == "seek" ? current.positionSeconds : nil
        )
        guard let payload = try? JSONEncoder().encode(body),
              var request = request(method: "POST") else { return }
        request.httpBody = payload
        request.setValue("application/json", forHTTPHeaderField: "Content-Type")
        Task {
            _ = try? await URLSession.shared.data(for: request)
            try? await Task.sleep(nanoseconds: 350_000_000)
            fetchState()
        }
    }

    private func apply(_ remote: RemoteMediaState) {
        state = remote
        var info: [String: Any] = [
            MPMediaItemPropertyTitle: remote.title.isEmpty ? "正在播放" : remote.title,
            MPMediaItemPropertyArtist: remote.subtitle.isEmpty ? "CAATV Desktop" : remote.subtitle,
            MPMediaItemPropertyAlbumTitle: "CAATV Desktop",
            MPNowPlayingInfoPropertyElapsedPlaybackTime: max(0, remote.positionSeconds),
            MPNowPlayingInfoPropertyPlaybackRate: remote.playing ? max(0.25, remote.playbackRate) : 0,
            MPNowPlayingInfoPropertyDefaultPlaybackRate: max(0.25, remote.playbackRate),
            MPNowPlayingInfoPropertyExternalContentIdentifier: "\(remote.kind):\(remote.targetId)",
            MPNowPlayingInfoPropertyIsLiveStream: remote.durationSeconds <= 0,
        ]
        if remote.durationSeconds > 0 {
            info[MPMediaItemPropertyPlaybackDuration] = remote.durationSeconds
        }
        MPNowPlayingInfoCenter.default().nowPlayingInfo = info
        updateCommandAvailability(remote)
        UIApplication.shared.beginReceivingRemoteControlEvents()
    }

    private func updateCommandAvailability(_ remote: RemoteMediaState?) {
        let center = MPRemoteCommandCenter.shared()
        center.playCommand.isEnabled = remote?.canPlay == true
        center.pauseCommand.isEnabled = remote?.canPause == true
        center.nextTrackCommand.isEnabled = remote?.canNext == true
        center.previousTrackCommand.isEnabled = remote?.canPrevious == true
        center.skipForwardCommand.isEnabled = remote?.canSeek == true
        center.skipBackwardCommand.isEnabled = remote?.canSeek == true
        center.changePlaybackPositionCommand.isEnabled = remote?.canSeek == true
        center.togglePlayPauseCommand.isEnabled = false
        center.stopCommand.isEnabled = false
    }

    private func request(method: String) -> URLRequest? {
        guard let endpoint = endpointURL(), !token.isEmpty else { return nil }
        var request = URLRequest(url: endpoint)
        request.httpMethod = method
        request.timeoutInterval = 4
        request.cachePolicy = .reloadIgnoringLocalCacheData
        request.setValue("application/json", forHTTPHeaderField: "Accept")
        request.setValue(token, forHTTPHeaderField: "X-CAATV-Token")
        request.setValue("mobile-native", forHTTPHeaderField: "X-CAATV-Client")
        return request
    }

    private func endpointURL() -> URL? {
        guard let baseURL,
              var components = URLComponents(url: baseURL, resolvingAgainstBaseURL: false) else { return nil }
        components.path = "/api/mobile/media"
        components.query = nil
        components.fragment = nil
        return components.url
    }

    private static func sameOrigin(_ left: URL, _ right: URL) -> Bool {
        let leftPort = left.port ?? (left.scheme?.lowercased() == "https" ? 443 : 80)
        let rightPort = right.port ?? (right.scheme?.lowercased() == "https" ? 443 : 80)
        return (left.scheme == "http" || left.scheme == "https")
            && left.scheme?.lowercased() == right.scheme?.lowercased()
            && left.host?.lowercased() == right.host?.lowercased()
            && leftPort == rightPort
            && (left.path.isEmpty || left.path == "/")
    }
}
