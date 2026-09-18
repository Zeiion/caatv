# 发布流程

## 发布前

1. 从干净检出执行 `npm ci`、`npm test`、`npm run test:race` 和 `npm run test:ui`。
2. 运行 `npm audit`，检查 Go 与 Rust 依赖的适用公告；依赖锁文件随更新提交。
3. 修改 CSS 后执行 `npm run build:css`，确认生成文件已提交。资源版本变化要同步 HTML 和 `sw.js`，旧 PWA 应能更新。
4. 按 [测试说明](TESTING.md) 执行目标平台实机验收，记录已验证和未验证的能力。
5. 更新版本、PRD、任务记录和变更说明；桌面版本需要保持 `desktop/tauri-shell/package.json`、锁文件、`Cargo.toml`、`Cargo.lock` 和 `tauri.conf.json` 一致。

## 独立服务

`npm run build` 使用平台脚本生成内嵌静态资源的 Go 服务压缩包。产物应包含 README、LICENSE、安全说明、第三方许可和相关 docs。不要把 `.caatv`、测试输出、个人日志或配对信息打包。

Windows 从 PowerShell 构建；macOS / Linux 使用 Bash。独立服务的非 Windows 包用于开发和协议验证，不宣称具备真实系统遥控能力。

## 桌面壳

先在 `desktop/tauri-shell` 执行 `npm run prepare:sidecar`，再运行 `cargo test --release --manifest-path src-tauri/Cargo.toml` 检查内嵌服务释放、更新失败清理与实际可执行性。

从仓库根目录执行 `npm run tauri:build`，准备脚本会构建并嵌入目标平台的 Go sidecar。Rust 与平台工具链必须可用，Windows 还需要相应的 MSVC / WebView2 环境。签名证书由发布者配置，不提交到仓库。

测试安装、启动、关闭隐藏、托盘退出、手动重启服务和升级后 sidecar 更新。检查已安装目录运行的服务，不能只检查仓库构建目录。发布包附带所分发依赖的完整许可证；若额外打包 mpv，需单独核对该构建包含的组件与分发要求。

## 移动端

Android 使用 `mobile/android` 的 Gradle Wrapper，iOS 使用 `mobile/ios` 的项目生成与 Xcode 流程，具体命令见 [mobile/README.md](../mobile/README.md)。Debug APK 仅用于测试，不应被当作生产签名发布。

## 分发

对最终压缩包或安装包生成 SHA-256 校验值，在发布说明列出平台、版本、提交号、已执行检查和已知限制。先完成以上验证，再由维护者决定创建 tag 或公开发布。本地构建成功不等于已经发布。

仓库内 CI 工作流适用于 GitHub 镜像；Gitee 或其他平台可以执行相同的本地命令。工作流运行结果需要以托管平台上的实际执行记录为准。
