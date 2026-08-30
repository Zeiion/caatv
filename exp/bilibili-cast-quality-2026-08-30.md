# Bilibili 投屏最高画质与切换（2026-08-30）

## 目标与根因

哔哩必连的 `PlayUrl` 同时携带临时播放地址和可用于重新取流的 `nva_ext`。旧实现先采用手机端给出的临时地址，因此手机此前选择的低清档会直接延续到电脑；只有地址无效时才调用 Bilibili TV 取流接口，而且接口默认 `qn=80`（1080P），没有解析实际返回画质或可选档位。

## 实现

- 有完整刷新上下文时，首次投屏忽略手机端的低清意愿，以 `qn=127` 和 `fourk=1` 请求最高可用画质；由 Bilibili 根据片源、账号权限和接口能力返回实际档位。请求失败时保留原临时地址作为兼容回退。
- 解析 `quality`、`accept_quality`、`accept_description` 与 `support_formats`，在 Cast 状态中只公开画质码、显示名和可选项，不公开 `accessKey`。
- Remote 与 Desktop 当前投屏卡显示“当前实际画质”原生选择器；异步切换期间禁用控件并设置 `aria-busy`，成功后显示实际档位，自动降档时提示“当前最高可用”。
- `set_quality` 与 NVA `SwitchQuality` 复用同一条换流路径。切换时保持 Cast 会话 ID、当前进度、倍速、扬声器和显示器，更新临时地址后用 `reload` 重新加载。
- 清晰度选项按画质码从高到低排列；接口描述缺失时使用内置中文名称回退。

## 可复现命令

```powershell
go test ./internal/app
go test ./...
node scripts/verify-mobile.mjs
node --check ui/static/assets/remote-v2.js
node --check ui/static/assets/desktop-v2.js

cd desktop/tauri-shell
npm run tauri:build:windows
```

## 结果

| 检查 | 结果 |
| --- | --- |
| Bilibili 定向回归 | 首播请求 `qn=127`；模拟接口返回 4K 后状态显示 4K；切换到 1080P 后保留 42 秒进度、会话 ID 与 `reload` 指令；序列化结果不含 access key |
| Go 全量回归 | `go test ./...` 通过，约 8.2 秒（与前端契约同批执行） |
| 前端契约 | 49 组通过；Remote 199 项、Desktop 134 项，包含画质选择器、`set_quality`、v100 资源与 JavaScript 语法 |
| Remote 实页 | 375×812 与 812×375 的文档宽度均等于视口，无横向溢出；圆表模式默认关闭；控制台无 warning / error |
| Desktop 实页 | 1280×720：文档宽 1265 / 视口 1280；375×812：文档宽 360 / 视口 375；无横向溢出或控制台错误，加载 static v100 |
| Desktop 构建 | 0.1.25 NSIS 构建通过，30.551 秒；安装包 9,249,877 bytes，SHA-256 `A617196ED39B0E8C36485AB66ED6072989283A9BD561EC93EB3B9EDD26D31972` |
| 安装态 | NSIS 静默覆盖安装退出码 0；文件版本 0.1.25；重启后 `:4545/remote`、`:4545/desktop` 和 `/api/host` 均返回 200，页面引用 static v100 |

## 接口说明

画质码与最高档请求策略参考社区维护的 Bilibili API 文档：`127` 为最高请求档，返回的 `quality` 表示实际档位，`accept_quality` 表示可选档位。实际可用画质仍由 Bilibili 服务端、账号权益和片源决定，因此界面始终展示接口返回的实际结果，不承诺固定达到 4K / 8K。
