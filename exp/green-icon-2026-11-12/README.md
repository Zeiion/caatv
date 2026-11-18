# 黑绿图标与投屏浮层 · 2026-11-12

日期 Asia/Shanghai。图标使用内置 imagegen 编辑旧原图：橘色改绿色，奶油色改中性白，背景/屏幕改近黑；保留猫头和播放鼻子。旧图和提示词在 icon-before.png / prompt-before.txt；新原图、完整提示词及导出哈希在 docs/brand/。图像生成具有随机性，保存原图后可重现尺寸导出。

投屏面板默认收起，仅保留小型“投屏控制”入口；展开宽度不超过 310px，按钮维持 44px 触控高度并保持单行。鼠标离开/焦点移出 2.5s 后收起；操作中保持可见，Escape 收起并回到入口。右上 OSD 最大 220px，显示 1.6s；窄屏展开面板时暂隐 OSD，避免相互遮挡。播放器、音视频及投屏控制 API 不变。

## 验证

- 17 份图标导出并验证格式、哈希，preview-brand-icons.py 校验耗时 0.843s。查看了 16–256px 对比。
- 375/1440px 浮层回归通过：默认收起、单行按钮、自动隐藏、键盘焦点保护/Escape、OSD 大小与时长、无溢出；15.56s。使用固定网页投屏 fixture，不访问用户签名视频 URL，不冒称实际哔哩哔哩播放验收。
- 资源检查、Mobile 49 组和 Service Worker 回归通过；更新 5 张文档截图。
- 图标与离线资源版本 v121/v122；Desktop 0.1.41 最终构建 35.47s（Rust release 23.08s）。早先图标单独构建已被最终合并构建替代。
- 包内 8 项 HTTP 资源与源码一致，桌面 exe 包含当前 sidecar，0.990s。验证脚本初次错误请求 /cast.html 返回 404，修正为 /cast；随后短暂超时，调为 15s 超时并重跑成功。
- 安装包 9,618,678 bytes；SHA256 `4ee66a40a46a288b8baa182bb7026b704fd1a2eef4fac1fd11f68c99e2476a62`。
- 更新前检查投屏已停止。但自动审批拒绝覆盖安装/重启命令，仅返回 blocked by policy，无具体原因；没有绕过限制。本机仍为 0.1.40，本轮未完成安装态验收。

## 命令与图片映射

```powershell
python scripts/export-brand-icons.py
python scripts/preview-brand-icons.py
node scripts/test-cast-overlay.mjs
node scripts/check-assets.mjs
node scripts/verify-mobile.mjs
node scripts/test-service-worker.mjs
node scripts/capture-doc-screenshots.mjs
$env:CAATV_FORCE_SIDECAR_REBUILD='1'
npm run tauri:build --prefix desktop/tauri-shell
python exp/green-icon-2026-11-12/verify-package.py
# 用户完成覆盖安装并重启后方可运行：
python exp/green-icon-2026-11-12/verify-installed.py
```

scripts/preview-brand-icons.py：旧/新原图 → comparison.png 与 comparison-plain.png，两版无网格，verification.json 记录映射。scripts/test-cast-overlay.mjs：scripts/lib/ui-fixture.mjs 与固定投屏状态 → cast-overlay/compact-375.png、compact-1440.png、results.json。scripts/capture-doc-screenshots.mjs：模拟数据与页面 → docs/images/，screenshots.json 记录具体映射。界面截图保留界面文字。本任务不涉及 NSDiff 实验。
