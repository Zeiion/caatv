# 第三方组件

CAATV 的 MIT 许可证仅覆盖项目自身代码，依赖保留各自许可证。版本以 `go.mod` / `go.sum`、npm 锁文件和 `Cargo.lock` 为准。

主要组件包括 Go 标准库、go-winio、Gorilla WebSocket、go-qrcode、golang.org/x/sys、Tailwind CSS、Playwright 和 Tauri。Android / iOS 工程还使用各自平台 SDK 与构建依赖。

独立 Go 服务分发所需的 Go 模块许可文本位于 `licenses/go/`。浏览器测试依赖 Playwright（Apache-2.0），Tailwind CSS 使用 MIT 许可；构建依赖的完整文本随各自包提供。桌面和移动安装包发布时应根据最终依赖树补充相应许可文本，不以本清单代替完整分发许可。

mpv 是可选外部播放器，默认服务构建不下载或捆绑它。若维护者另行捆绑 mpv，应核对所选二进制及其所有编解码组件的许可证并附带必要材料。
