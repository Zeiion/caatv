<p align="center">
  <img src="docs/images/icon.png" width="112" height="112" alt="CAATV app icon">
</p>

# CAATV · Computer as a TV

**English** · [简体中文](README.zh-CN.md)

Run CAATV on a Mac, Windows PC, or Linux computer and use your phone on the same Wi-Fi to cast media and manage the playback queue. With a Windows receiver, you can also use the phone as a trackpad and keyboard or adjust the volume of individual apps. Open the remote in your mobile browser or connect through the Android or iOS app. Pairing and settings stay on the PC, and no cloud account is required.

[Connect your phone](#connect-your-phone) · [Run from source](#run-from-source) · [Build](#build) · [Usage and troubleshooting](docs/USAGE.md) · [License](LICENSE)

## Connect your phone

1. Connect your computer and phone to the same trusted local network. Start the standalone service, or open CAATV Desktop on macOS or Windows.
2. On the PC, open the [host console](http://127.0.0.1:4545/host). Scan its QR code with your phone, or open `http://<PC-IP>:4545/remote` using the PC's LAN address.
3. The default **Trusted LAN** setting allows pairing without a code. Turn it off in the host console to require each new phone to enter the pairing code shown on the PC.
4. On the phone, choose **投屏 (Cast)** to send a media link or local file. With a Windows receiver, **遥控 (Remote)** also lets you control the mouse and keyboard.

Paired devices can control the PC. Use a trusted network and keep the service port off the public internet. The security guide covers unpairing, browser helper credentials, and access rules. [Security guide](SECURITY.md)

## Features

| Task | What you can do |
| --- | --- |
| Windows remote control | Switch between directional controls, touchpad gestures, keyboard input, and controls for the active playback source. Multiple paired phones can share control. |
| Casting and queues | Play a media URL or upload a local audio or video file. Queue the next item, revisit history or favorites, and adjust position, volume, or speed when the source supports it. |
| Bilibili danmaku | Send a short message to the receiver screen during a supported cast. To watch the video with its Bilibili comments, open the official player on the computer. Open the same video on your phone to post with your account. |
| Windows media and audio | Control individual media sessions, adjust per-app volume, select audio outputs, and restore previous volume levels after audio focus ends. |
| PC and display management | Identify displays, move windows between them, launch apps, run macros, schedule power actions, transfer files, and use Wake-on-LAN. |
| Receiver protocols | Receive content through CAATV Cast, DLNA/UPnP, FCast, or CAATV's DIAL application endpoint. [Protocol and site compatibility](docs/USAGE.md) |
| Native apps | Closing the desktop window keeps the receiver in the tray. If its service exits unexpectedly, the app restarts it with increasing delays. The Android and iOS projects add LAN discovery, a WebView remote, and system media controls. |

The phone interface has four tabs: **首页 (Home)**, **遥控 (Remote)**, **投屏 (Cast)**, and **更多 (More)**. More opens the host tools for advanced settings. Small screens and landscape layouts use the same remote.

## Screenshots

<table>
  <tr><th>Phone home screen</th><th>Remote controls</th></tr>
  <tr>
    <td><img src="docs/images/remote-home.png" width="280" alt="A connected PC with buttons to open the remote or cast media"></td>
    <td><img src="docs/images/remote-controls.png" width="280" alt="Phone remote with directional, touchpad, and keyboard modes"></td>
  </tr>
</table>

![Desktop receiver with its pairing code and connection controls](docs/images/receiver-desktop.png)

<details>
<summary>Show the host console</summary>

![Host console with connections, devices, and system tools](docs/images/host-console.png)

</details>

The web interface starts in light mode. Use the theme button to switch to dark mode and save your preference. The phone remote, receiver, host tools, and desktop app share the same design tokens. Screenshots use sample receiver data. [Design guidelines](DESIGN.md) · [Product principles](PRODUCT.md) · [Screenshot generation](docs/SCREENSHOTS.md)

## Platform and playback support

On macOS, run CAATV Desktop.app or the standalone service to pair a phone, send media, and manage the queue. Linux can also run the standalone receiver. Mouse and keyboard input, display management, and per-app system audio controls currently require a Windows receiver. The phone browser or PWA requires no app installation. Some browser features require HTTPS or platform support. [Native mobile setup and device requirements](mobile/README.md)

Casting plays the content on the PC. Phone screen mirroring is outside its scope. For direct media links, the receiver uses mpv when available and falls back to HTML5 playback with the browser's supported formats. DRM, account access, expiring links, and site changes can limit playback. Hardware-dependent features such as DDC/CI monitor controls and per-app audio routing need testing on the target PC. The project is under active development. See the dated test results for platform and device coverage. [Verification records](docs/VERIFICATION.md) · [Test and experiment log](result.md)

## Run the standalone service

Extract the archive for your platform and run `caatv.exe` on Windows or `./caatv` on macOS or Linux. The service includes its web pages and listens on port 4545 by default. Open the [host console](http://127.0.0.1:4545/host) on the PC. The standalone package runs without Node.js or Go.

Press Ctrl+C to stop a foreground service. For background operation, use the included `caatv.ps1` or `caatv.sh` script with the `package-start` and `stop` commands.

## Run from source

Install Go 1.22 or newer, Node.js 22 or newer, and npm. Use a maintained Go toolchain for production builds. From a terminal:

```bash
git clone https://github.com/Zeiion/caatv.git
cd caatv
npm ci
```

For local development on Windows, run this in PowerShell:

```powershell
npm run dev -- -Local
```

On macOS or Linux:

```bash
npm run dev -- --local
```

This binds HTTP to loopback. LAN discovery and FCast still start. To connect a phone, run `npm run dev` without the local flag and allow incoming connections on the Windows private network. To disable discovery and FCast for web development, see the [local-only HTTP setup](docs/USAGE.md#仅本机-http-模式).

You can also start the Go service directly with the web assets embedded in the executable:

```bash
npm run build:css
go run ./cmd/caatv-server -addr :4545 -data-dir .caatv
```

| Route | Purpose |
| --- | --- |
| `/remote` | Phone remote and casting |
| `/desktop` | Receiver status and current playback |
| `/host` | Local pairing, devices, files, displays, and diagnostics |
| `/cast` | HTML5 playback receiver |

## Development and tests

```bash
npm test                         # Go vet, Go tests, JavaScript syntax, assets, and behavior checks
npm run test:race                # Go race detector on a supported toolchain
npx playwright install chromium
npm run test:ui                  # Phone, landscape, small-screen, and desktop browser tests
npm run build:css                # Regenerate CSS after editing the Tailwind source
```

Browser tests use temporary data and fixtures. Results and screenshots are written to `artifacts/ui-review/`. To regenerate the README screenshots, run `npm run docs:screenshots`. [Testing guide](docs/TESTING.md) · [Verification records](docs/VERIFICATION.md) · [Changelog](CHANGELOG.md)

## Build

```bash
npm run build           # Package the standalone Go service for the current platform
npm run package:start   # Start the packaged service
npm run status
npm run logs
npm run stop
```

The default Windows build produces `dist/caatv-windows-amd64/caatv.exe` and a ZIP archive. macOS and Linux builds produce `dist/caatv-<goos>-<goarch>/caatv` and a tar.gz archive.

Building the Tauri desktop app also requires Rust and the platform build dependencies:

```bash
npm run tauri:dev
npm run tauri:build
```

On Windows, launch `caatv-desktop-shell.exe`. The app extracts and manages its bundled Go service. Rebuild the desktop app after changing the service. The release guide covers signing, mobile packaging, and providing the corresponding source alongside binaries. [Release guide](docs/RELEASING.md)

## Project layout

| Directory | Contents |
| --- | --- |
| `cmd/caatv-server/` | Service entry point, logging, and shutdown |
| `internal/app/` | Routes, access control, actions, casting, and discovery protocols |
| `internal/control/` | Windows system controls and demonstration backends for other platforms |
| `internal/store/` | Pairing, configuration, and playback history |
| `ui/static/` | Phone remote, host console, desktop receiver, and playback pages |
| `mobile/` | Native Android and iOS projects |
| `desktop/tauri-shell/` | Desktop app and bundled service build |
| `scripts/` | Development, packaging, and verification commands |
| `docs/` | Architecture, usage, testing, and release guides |

For implementation details, see the [architecture guide](docs/ARCHITECTURE.md). Project requirements, planned work, and the task history are tracked in the [PRD](caatv_requirements_for_codex.md), [task backlog](TODO.md), and [task log](todo-list.md). The `exp/` directory contains dated investigations and experiments.

## Contributing and license

For bugs, include the version, reproduction steps, and redacted logs. For a UI issue, include the screen size, browser version, and a screenshot with private information removed. Report security issues privately using the security guide. [GitHub Issues](https://github.com/Zeiion/caatv/issues) · [Contributing](CONTRIBUTING.md) · [Security](SECURITY.md) · [Code of conduct](CODE_OF_CONDUCT.md)

Copyright © 2026 Zeiion and the CAATV contributors. Current project code is licensed under **GPL-3.0-only**. When distributing binaries of CAATV or a modified version, provide the corresponding source and license to recipients as required by GPLv3. Earlier releases published under MIT retain their original terms. Third-party components retain their own licenses. [GPLv3 license](LICENSE) · [Legacy MIT license](licenses/CAATV-MIT-legacy.txt) · [Third-party notices](THIRD_PARTY_NOTICES.md)
