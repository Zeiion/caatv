# 中性深浅主题 · 2026-11-15

按用户反馈解除界面与 Logo 的配色绑定：浅色近纯白，深色中性黑灰，主操作黑白高对比，成功/错误保留语义色。Logo 不变。主题选择与浅色默认行为不变。

源令牌：ui/static/assets/design-system.css；调整脚本 update-theme.py。npm run build:css 同步桌面并生成 CSS。浏览器 theme-color 和 manifest 已同步；缓存 v126；Desktop 0.1.45。

验证命令：

```powershell
npm run build:css
node scripts/test-theme.mjs
node scripts/check-assets.mjs
node scripts/test-service-worker.mjs
node scripts/verify-mobile.mjs
node scripts/capture-doc-screenshots.mjs
$env:CARGO_NET_OFFLINE='true'
npm --prefix desktop/tauri-shell run tauri:build
python exp/neutral-theme-2026-11-15/verify-package.py
python exp/neutral-theme-2026-11-15/verify-installed.py
```

20 项主题检查通过，6460ms；375/1440px，五个页面，两套主题，正文和可见主次操作对比度至少 4.5。49 组移动契约通过，资源与 Service Worker 通过。theme-review/ 保存原始截图与测量数据，截图由 scripts/test-theme.mjs 和隔离 fixture 生成。

构建中发现版本号批量替换误将 tracing 0.1.44 改为 0.1.45，导致 Cargo 尝试刷新索引；恢复 tracing 0.1.44，并将脚本限定为仅修改应用的 Cargo.lock 段，离线重建。无新增依赖。

包内资源校验与安装核验脚本保留于本目录。安装验证允许 Tauri NSIS 正常 UNK→NSS 标记，其余已安装二进制必须与构建相同；检查实际 HTTP 服务的主题 CSS、脚本、图标和缓存内容。
