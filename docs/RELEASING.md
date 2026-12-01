# 发布流程

## 发布前

1. 从干净检出执行 `npm ci`、`npm test`、`npm run test:race` 和 `npm run test:ui`；首次浏览器测试先运行 `npx playwright install chromium`。
2. 运行 `npm audit`，检查 Go 与 Rust 依赖的适用公告；依赖锁文件随更新提交。
3. 修改 CSS 后执行 `npm run build:css`，确认生成文件已提交。资源版本变化要同步 HTML 和 `sw.js`，旧 PWA 应能更新。
4. 按 [测试说明](TESTING.md) 执行目标平台实机验收，记录已验证和未验证的能力。
5. 更新版本、PRD、`TODO.md`、`result.md` 和变更说明；桌面版本需要保持 `desktop/tauri-shell/package.json`、锁文件、`Cargo.toml`、`Cargo.lock` 和 `tauri.conf.json` 一致。根目录 npm 开发工具包、桌面壳和移动 App 有独立版本，不应仅修改 README 中的版本文字。
6. 页面变更运行 `npm run docs:screenshots`，人工查看 README 图片与元数据；图标变更使用保留的原始位图和导出脚本更新所有目标，见 [截图与品牌资源维护](SCREENSHOTS.md)。

## 独立服务

`npm run build` 使用平台脚本生成内嵌静态资源的 Go 服务压缩包。产物应包含 README、LICENSE、安全说明、贡献及行为准则、第三方许可和相关 docs。检查 README 图片与相对文档链接在解压后仍可用。不要把 `.caatv`、测试输出、个人日志或配对信息打包。

Windows 从 PowerShell 构建；macOS / Linux 使用 Bash。独立服务的非 Windows 包用于开发和协议验证，不宣称具备真实系统遥控能力。

## 桌面壳

从仓库根目录安装桌面壳锁定依赖并检查内嵌服务释放、更新失败清理与实际可执行性：

```bash
npm ci --prefix desktop/tauri-shell
npm run prepare:sidecar --prefix desktop/tauri-shell
cargo test --locked --release --manifest-path desktop/tauri-shell/src-tauri/Cargo.toml
```

从仓库根目录执行 `npm run tauri:build`，准备脚本会构建并嵌入目标平台的 Go sidecar。Rust 与平台工具链必须可用，Windows 还需要相应的 MSVC / WebView2 环境。签名证书由发布者配置，不提交到仓库。

测试安装、启动、关闭隐藏、托盘退出、手动重启服务和升级后 sidecar 更新。检查已安装目录运行的服务，不能只检查仓库构建目录。发布包附带所分发依赖的完整许可证；若额外打包 mpv，需单独核对该构建包含的组件与分发要求。

## 移动端

Android 使用 `mobile/android` 的 Gradle Wrapper，iOS 使用 `mobile/ios` 的项目生成与 Xcode 流程，具体命令见 [mobile/README.md](../mobile/README.md)。Debug APK 仅用于测试，不应被当作生产签名发布。

## 分发

对每份 GPLv3 安装包或独立服务，在同一下载位置附上与该二进制对应的源码归档，或提供指向确切版本的免费源码下载链接。源码包含构建和安装脚本及所需的依赖信息。维护二进制下载期间同时维护源码下载。

检查解包后的 `LICENSE`、`THIRD_PARTY_NOTICES.md` 和 `licenses/`。对照最终产物的依赖树补齐第三方许可证、版权及适用的 NOTICE。桌面 Rust 依赖按目标平台运行 `cargo tree --locked --edges normal --target <target> --manifest-path desktop/tauri-shell/src-tauri/Cargo.toml`。Android 可从 `mobile/android` 运行 `./gradlew :app:dependencies --configuration releaseRuntimeClasspath`，核对内嵌的 Debug APK 时使用 `debugRuntimeClasspath`。构建产物和发布资料须覆盖实际分发的组件，包含随 Go 服务提供下载的 Android APK。

Windows x64 的 Rust 许可清单使用 `python scripts/generate-rust-notices.py x86_64-pc-windows-msvc licenses/rust/windows-x86_64.txt` 从锁定依赖生成。换目标时改用对应的 Rust target 和输出文件名。升级工具链时，从对应 Rust 发行版更新标准库版权材料。升级 WebView2 Loader 时，从对应的 Microsoft NuGet 包更新许可和 NOTICE。

用同一工作树构建并签名 APK，再用 `scripts/stage-mobile-download.ps1 -ApkPath <APK>` 同时更新安装包与配套源码 ZIP。默认归档当前移动源码，包括尚未提交的修改和新增文件。若 APK 来自特定提交，可显式传入 `-SourceRevision <构建提交>`。手机端的“连接与偏好”提供两个局域网下载入口。

Android 构建将许可材料打包至 `assets/licenses/`。更新 APK 后解包核对 `CAATV-GPL-3.0.txt`、`CAATV-MIT-legacy.txt`、`NOTICE.txt` 和 `Apache-2.0.txt`，确认依赖版本与运行时依赖树相符，再将 APK 放入桌面内嵌下载目录。

对最终压缩包或安装包生成 SHA-256 校验值，在发布说明列出平台、版本、提交号、已执行检查和已知限制。先完成以上验证，再由维护者决定创建 tag 或公开发布。本地构建成功不等于已经发布。

Windows 可使用 `Get-FileHash -Algorithm SHA256 -LiteralPath <产物路径>`；Linux 使用 `sha256sum <产物路径>`，macOS 使用 `shasum -a 256 <产物路径>`。针对实际上传的最终文件计算，打包或签名后需重新计算。校验值用于检查下载一致性，不替代发布者签名。

发布记录至少包含：版本与提交号、目标平台和架构、工具链版本、产物文件名与校验值、安装或升级方式、通过与失败的检查、未执行的实机验收、已知不兼容功能。不得把历史实验的通过记录作为新版本已执行的验证。

仓库内 CI 工作流适用于 GitHub 镜像；Gitee 或其他平台可以执行相同的本地命令。工作流运行结果需要以托管平台上的实际执行记录为准。
