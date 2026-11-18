# 布偶猫品牌与深浅主题 · 2026-11-15

最新需求：奶白毛色、可可眼影状天然花纹；全软件默认浅色，提供对应深色。原黑绿需求被本次反馈替代。

使用 [ip-as-logo](https://github.com/s1dashu/ip-as-logo-skill)，本目录保存技能与示例快照。内置 imagegen 未披露模型 ID；六次独立生成，main-prompt constraints，完整约束见逐张提示词。原图均为 1254×1254，全部保留，无筛选重试。统一左下角构图，圆润幼态布偶猫；A 强调倒 V 鼻梁，B 强调团子圆脸，C 强调宽脸与眼周花纹，让接收与遥控软件更亲切。

| 方向 | 浅色 | 深色 |
| --- | --- | --- |
| A 倒 V 鼻梁 | [A1](../../docs/brand/candidates-2026-11-15/A1.png) · [prompt](../../docs/brand/candidates-2026-11-15/A1.txt) | [A2](../../docs/brand/candidates-2026-11-15/A2.png) · [prompt](../../docs/brand/candidates-2026-11-15/A2.txt) |
| B 团子圆脸 | [B1](../../docs/brand/candidates-2026-11-15/B1.png) · [prompt](../../docs/brand/candidates-2026-11-15/B1.txt) | [B2](../../docs/brand/candidates-2026-11-15/B2.png) · [prompt](../../docs/brand/candidates-2026-11-15/B2.txt) |
| C 宽脸眼影 | [C1](../../docs/brand/candidates-2026-11-15/C1.png) · [prompt](../../docs/brand/candidates-2026-11-15/C1-prompt.txt) | [C2](../../docs/brand/candidates-2026-11-15/C2.png) · [prompt](../../docs/brand/candidates-2026-11-15/C2-prompt.txt) |

每张采用奶白/可可两组主体色，浅燕麦或暖炭黑背景；具体颜色映射保存在各自 prompt。A1 按预先约定接入平台图标，不对六张排序。旧原图和提示词保存为 icon-before.png、prompt-before.txt。平台尺寸仅作常规导出，原始候选不变。

主题由 ui/static/assets/design-system.css 定义，默认浅色，已有用户主题选择保留。成功状态保留独立绿色，错误状态保留红色。截图由 scripts/test-theme.mjs 读取真实页面和隔离 fixture 生成于 theme-review/；不连接真实投屏设备。

复现：

```powershell
python scripts/export-brand-icons.py
npm run build:css
node scripts/test-theme.mjs
node scripts/check-assets.mjs
node scripts/verify-mobile.mjs
node scripts/verify-desktop-shell.mjs
node scripts/test-service-worker.mjs
node scripts/test-cast-overlay.mjs
node scripts/capture-doc-screenshots.mjs
$env:CAATV_FORCE_SIDECAR_REBUILD='1'
npm --prefix desktop/tauri-shell run tauri:build
python exp/mascot-2026-11-15/verify-package.py
```

主题检查：20 项通过，耗时 6992ms，包含五个页面、375/1440px、两套主题；正文和可见主/次按钮对比度至少 4.5。完整测量见 theme-review/results.json。移动契约 49 组、桌面契约 16 项、静态引用检查通过。曾遇到移动验证仍断言旧主题色的问题，已同步页面、manifest 与验证器为浅色默认并重跑通过。

构建日志见 build.log；安装包嵌入资源校验由 verify-package.py 产生记录。此前自动安装遭自动审批拒绝，本次不重试安装，构建结果与已安装版本分开记录。
