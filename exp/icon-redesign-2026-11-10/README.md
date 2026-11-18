# CAATV 吉祥物图标重设计 · 2026-11-10

日期按 Asia/Shanghai；本任务为 CAATV 品牌设计，不涉及 NSDiff 模型实验。

## 设计与来源

保留奶油橘猫身份，将猫头与电视轮廓融合：森林绿屏幕、奶油色双眼、播放三角鼻子和不对称橘色额头。去掉旧版胡须、虹膜与玻璃反射，减少缩小时的细节损失。原图不含文字，无网格。

当前环境未找到用户指定的 `ip-as-logo-skill`；使用已安装的 imagegen 技能及内置图像工具，以旧图作为身份参考生成一次新版。工具未返回可核验模型 ID；不虚构具体模型或精确生成耗时。生成具有随机性，平台导出以保存的原图为可复现输入。

- 旧原图：`icon-before.png`；旧提示词：`prompt-before.txt`。
- 新原图：`../../docs/brand/icon-master.png`；完整新提示词：`../../docs/brand/icon-prompt.txt`。
- 导出脚本：`../../scripts/export-brand-icons.py`；路径、源图哈希、Pillow 版本与全部输出哈希：`../../docs/brand/exports.json`。
- 对比脚本：`../../scripts/preview-brand-icons.py`，读取旧、新原图，仅缩放拼版，不重绘图形。
- 对比图：`comparison.png` 带标注；`comparison-plain.png` 无标注。两版均按 256/128/64/48/32/24/16px 实际尺寸排列，无网格。
- `verification.json` 保存对比输入输出映射、17 个平台资源的格式/尺寸、校验结果与执行耗时；`checks.json` 保存命令日志及耗时。

## 复现

在仓库根目录运行（本次环境 Windows / Python / Pillow 10.2.0 / Node v20.13.1）：

```powershell
python scripts/export-brand-icons.py
python scripts/preview-brand-icons.py
node scripts/check-assets.mjs
node scripts/verify-desktop-shell.mjs
node scripts/verify-mobile.mjs
node scripts/test-service-worker.mjs
node scripts/check-docs.mjs
```

| 检查 | 结果 | 本次耗时 |
| --- | --- | --- |
| 平台导出与哈希 | 17 份；PNG / ICO / ICNS 可解码，哈希与清单一致 | 见 verification.json |
| 小尺寸视觉 | 人工检查对比图，24/32px 的双眼、耳朵和播放鼻子可辨；16px 主要依靠猫头轮廓与双眼 | 无自动美学评分 |
| Windows / iOS 格式 | ICO 七档 16–256px；Tauri PNG 为 RGBA；iOS 1024px RGB 无透明通道 | 合并于平台资源校验 |
| 静态资源引用 | 15 assets / 4 pages / 2 manifest icons，通过 | 0.55s |
| Desktop 契约 | 16/16，通过 | 0.87s |
| Mobile 契约 | 49 组，通过 | 2.94s |
| Service Worker | 缓存、离线与清理回归通过 | 0.44s |
| 文档引用 | 首次因本文件尚未创建而失败；创建后通过，85 个本地目标 / 95 份 Markdown | 与预览重建合计 1.44s |

已同步 Web、PWA、DLNA、README、Tauri、Android 与 iOS 的源资源，图标 URL 与离线缓存更新为 v118。其他静态资源版本保留。未重新构建或安装各平台应用；运行中的旧安装包和历史界面截图不代表本轮新版图标。仓库原有未提交修改保留。
