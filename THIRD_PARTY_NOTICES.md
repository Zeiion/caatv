# 第三方组件

CAATV 的 GPL-3.0-only 许可证仅覆盖项目自身代码，依赖保留各自许可证。版本以 `go.mod` / `go.sum`、npm 锁文件和 `Cargo.lock` 为准。

CAATV 由 Zeiion 维护。项目版权归 Zeiion 和 CAATV 贡献者，见 [GPLv3 许可证](LICENSE)。

主要组件包括 Go 标准库、go-winio、Gorilla WebSocket、lumberjack、go-qrcode、golang.org/x/sys、Tailwind CSS、Playwright 和 Tauri。Android / iOS 工程还使用各自平台 SDK 与构建依赖。

- Go 标准库及服务模块的许可位于 `licenses/go/`。
- 页面附带的样式由 Tailwind CSS 3.4.17 生成，其 MIT 文本位于 `licenses/tailwindcss-3.4.17/LICENSE`。浏览器测试使用 Playwright（Apache-2.0）。
- Windows x64 桌面包附带 [Rust 依赖许可及源码索引](licenses/rust/windows-x86_64.txt)，包括 Tauri 和目标平台的 Cargo 运行时依赖。使用其他架构或操作系统构建时，应按目标重新生成。
- Windows x64 构建附带 [Rust 1.95.0 标准库版权材料](licenses/rust/stdlib-1.95.0/COPYRIGHT-library.html) 及 Microsoft WebView2 Loader 1.0.3650.58 的 [许可](licenses/rust/webview2-sdk-1.0.3650.58/LICENSE.txt) 和 [NOTICE](licenses/rust/webview2-sdk-1.0.3650.58/NOTICE.txt)。
- Android 构建将项目 GPLv3 和历史 MIT 许可、[JetBrains 依赖署名](licenses/android/NOTICE.txt)和 Apache 2.0 文本写入 APK 的 `assets/licenses/`。当前运行时依赖为 Kotlin 标准库 2.0.21 和 JetBrains Annotations 13.0。

公开发布桌面、独立服务或移动安装包前，请按实际产物补齐适用的第三方许可和版权说明，具体步骤见 [发布流程](docs/RELEASING.md)。

mpv 是可选外部播放器，默认服务构建不下载或捆绑它。若维护者另行捆绑 mpv，应核对所选二进制及其所有编解码组件的许可证并附带必要材料。
