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

`npm test` 包含 Go vet / 行为测试、所有当前页面脚本的语法检查、静态资源引用、移动/桌面契约和触控生命周期测试。`test:race` 单独启用 Go 竞态检测，需要支持的平台和 C 编译器。

浏览器测试使用临时本地 HTTP 服务和可控响应，在真实 Chromium 中验证页面交互，不发送真实 Windows 电源操作。结果和截图默认写入 `artifacts/ui-review/`。可设置 `CAATV_UI_REVIEW_OUTPUT` 更改目录，`CAATV_CHROME` 指向已有的 Chromium/Chrome 可执行文件。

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

本机已有 Chrome 时可用 `CAATV_CHROME` 指定可执行文件，并用 `CAATV_UI_REVIEW_OUTPUT` 指定截图目录；默认仍使用 Playwright 安装的 Chromium，CI 无需本机路径。执行 `npm run build:css` 后应同时检查 `app.css` 与 Tauri 的 `design-system.css`。
