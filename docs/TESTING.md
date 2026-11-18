# 测试与证据

## 可重复命令

```bash
npm ci
npm test
npm run test:race
npx playwright install chromium
npm run test:ui
npm run build
# 将下面路径换为当前平台构建的二进制
node scripts/smoke-server.mjs dist/caatv-darwin-arm64/caatv
```

`npm test` 包含 Go vet / 行为测试、页面及维护脚本的递归语法检查、静态资源和 PWA 图标尺寸、仓库内 Markdown 链接、移动/桌面契约、触控生命周期和 Service Worker 缓存行为测试。缓存测试验证白名单、失败响应、导航键归一化和旧缓存清理范围。需要完整 Git 检出、Go 和 Node.js 22 或更新版本；不依赖 Python。`test:race` 单独启用 Go 竞态检测，需要支持的平台和 C 编译器。

快速检查文档或资源时可分别执行 `npm run check:docs`、`npm run check:assets`。文档检查覆盖已跟踪及未被忽略的新增 Markdown 中的本地链接、图片、HTML `src` / `href` 和引用式链接定义；忽略代码示例，不联网探测外部地址，也不校验标题锚点。报错包含文件和行号。

`node scripts/test-tooling.mjs` 在临时仓库验证有效/失效文档链接和打包目录保护，也包含在 `npm test` 中。打包时只允许覆盖空目录或仅含已知分发文件的旧 CAATV 目录；目录内存在 `.caatv` 运行数据或其他文件时，改用新的 `-DistDir` / `--dist-dir`，不要为通过构建而删除用户数据。首次安装依赖使用 `npm ci`，遵循已提交的锁文件。

浏览器测试使用临时本地 HTTP 服务和可控响应，在真实 Chromium 中验证页面交互，不发送真实 Windows 电源操作。结果和截图默认写入 `artifacts/ui-review/`。可设置 `CAATV_UI_REVIEW_OUTPUT` 更改目录，`CAATV_CHROME` 指向已有的 Chromium/Chrome 可执行文件。

## README 截图

```bash
npx playwright install chromium
npm run docs:screenshots
```

截图脚本使用与浏览器回归共用的固定示例数据，输出到 `docs/images/`。提交前查看生成图片，核对当前导航、品牌图标、文字可读性和不同屏幕下的完整布局。README 图片属于有意发布的文档资源；真实设备截图、配对信息和个人播放记录不能直接作为示例。详情与各图用途见 [截图说明](SCREENSHOTS.md)。

## CI 与本地产物

GitHub 工作流在 Linux 执行核心检查、Go race、生成 CSS 一致性、Chromium 回归、服务冒烟和 Windows 交叉编译；macOS / Windows 桌面矩阵也执行核心检查，并使用 `Cargo.lock` 中的版本运行 Rust release 测试。桌面矩阵没有执行签名安装器或移动端构建。

CI 为每项任务设定超时，并取消同一分支过期的检查；浏览器结果保留 14 天。远端是否通过以实际流水线记录为准。本地 `.tmp/`、`artifacts/`、运行数据、环境变量文件和签名私钥均被忽略；`.gitignore` 不会移除已经跟踪的文件，提交前仍需检查 `git diff --cached`。

本机 Windows / Go 1.22.3 曾出现 `caatv/internal/app` 编译器并行停滞。确认属于自己的编译进程长期无 CPU 进展后，可结束该次构建并在新的终端设置 `$env:GOFLAGS = '-gcflags=caatv/internal/app=-c=1'` 重试；本次保持 `GOMAXPROCS=4` 即可成功。此参数只降低该包的编译器内部并行度，不改变服务运行时逻辑；不要据此终止无关 Go 进程。发布构建仍建议使用受维护的 Go 工具链，并记录实际版本及所有额外参数。

## 必须区分的验证

| 检查 | 能证明什么 | 不能证明什么 |
| --- | --- | --- |
| Go 行为测试 | 权限、状态转移、协议响应、持久化失败恢复 | 真实 Windows 驱动或第三方发送端 |
| Go race | 测试执行路径中的并发读写 | 未执行路径绝无竞态 |
| Node 契约 | 结构与桥接约定没有丢失 | 原生项目能够编译运行 |
| 浏览器回归 | 真实 DOM、按钮、草稿、布局和请求目标 | Windows 动作实际执行结果 |
| Windows 交叉编译 | Windows 源码可以构建 | Windows 实机行为 |
| 原生编译与设备检查 | 对应平台构建和实际系统集成 | 其他设备/系统版本的兼容性 |

## 本轮需覆盖的回归

- 移除手表模式后，旧本地偏好不再隐藏小屏完整导航。
- 键盘发送失败保留草稿，后台刷新不销毁触控板和编辑中的字段。
- 触控取消、失去捕获、切页与连接断开释放拖动。
- 状态写入失败保持磁盘与内存一致，修复故障后可以继续保存。
- 未配对设备不能读取配对秘密；外站不能调用本机免配对动作；助手凭据不能执行系统动作。
- 声音自动聚焦不覆盖手动控制，恢复后同一规则版本不能立即重新接管。

## 实机验收

发布前在 Windows 检查配对/解绑、双手机控制、触控拖动、直链和本地文件投屏、mpv/HTML5 降级、音频来源切换、显示器识别与移屏、睡眠恢复、托盘退出和安装升级。Android / iOS 检查发现、手工地址、锁屏媒体操作和后台恢复。记录系统版本、发送端版本、设备型号及未通过项，不把未执行项标为通过。

## 界面升级回归

浏览器用例还覆盖浅色正文对比度、可折叠设置的刷新保持、无文件到有文件的状态转换、投屏选项表单和原生桌面壳视图。桌面壳测试模拟 Tauri IPC，不操作真实系统。

可用 `CAATV_CHROME` 指定浏览器可执行文件，并用 `CAATV_UI_REVIEW_OUTPUT` 指定回归截图目录；未指定时，Windows 优先使用默认 Program Files 路径下已安装的 Chrome，不存在时与其他系统一样使用 Playwright 安装的 Chromium。CI 无需本机路径。文档截图固定写入 `docs/images/`。执行 `npm run build:css` 后应同时检查 `app.css` 与 Tauri 的 `design-system.css`。
