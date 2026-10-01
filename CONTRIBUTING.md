# 参与 CAATV

## 开发环境

使用 Go 1.22+、Node.js 22+，执行 `npm ci` 安装锁定的前端依赖。Windows 是实际系统控制的目标；其他平台使用 noop 执行器进行页面和协议开发。Rust、Android SDK 和 Xcode 仅在修改对应原生工程时需要。

从主分支创建工作分支，用 `npm run dev` 启动。仅做本机开发时，macOS / Linux 传 `-- --local`，Windows 传 `-- -Local`。运行时配置位于 `.caatv/`，请勿提交该目录、配对令牌、日志或个人媒体。

## 提交完整变更

- 在 `todo-list.md` 记录任务和验证结果；需求变化同步 `caatv_requirements_for_codex.md`。
- 页面优先适配手机，保留键盘焦点、明确的可访问名称、错误反馈和正在输入的草稿。
- 系统能力通过 `internal/control.Executor` 实现；HTTP 层负责认证和输入验证，业务动作复用统一执行路径。
- 配置只通过 `internal/store` API 修改，不能保存内部可变对象的引用。写入错误必须返回调用方。
- 对功能修复增加能失败并能证明修复的行为测试。不要仅以源代码字符串存在作为功能验证。
- 不要把调试说明或实现注释放进最终 UI。

## 提交前验证

```bash
npm test
npm run test:race
npm run test:ui
npm run build
```

首次运行浏览器测试先执行 `npx playwright install chromium`。修改 CSS 时运行 `npm run build:css` 并提交生成文件。修改原生工程时执行对应平台的构建与设备检查，不能用网页契约检查代替原生编译。

PR 说明写清楚问题、触发方式、修改后的行为、执行过的验证和仍需实机确认的边界。请把格式调整与功能变化控制在必要范围内，不提交无关生成文件。

## 报告问题

提供系统版本、CAATV 版本或提交号、复现步骤、预期与实际结果。协议问题补充发送端 App、网络结构和媒体类型。提交诊断报告前删除配对码、令牌、个人文件名和私人链接。

安全问题参见 [SECURITY.md](SECURITY.md)。

## 界面维护

修改界面前阅读 [产品原则](PRODUCT.md) 和 [设计规范](DESIGN.md)。共享颜色定义在 `ui/static/assets/design-system.css`，不要在各页面重新定义主题。`npm run build:css` 会同步原生壳所需的令牌副本；不要直接编辑该副本。

手机是首要验收端。改动需验证空状态、后台刷新、失败恢复、小屏和键盘操作；新增功能优先复用现有任务入口，避免继续增加重复面板。浏览器截图使用固定测试数据，不提交个人配对码或本机配置。
