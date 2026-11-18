# CAATV 品牌图标

2026-11-15 改为奶白与可可眼影花纹的布偶猫。当前 icon-master.png 为用户附图定稿 C-solid（奶白/可可毛色更实）；界面默认近纯白，深色为中性黑灰，不再跟随 Logo 毛色。

使用上游 ip-as-logo-skill 与内置 imagegen（未披露模型 ID），六张原始候选、精确提示词和配色映射见 [本次记录](../../exp/mascot-2026-11-15/README.md)。[当前提示词](icon-prompt.txt)、[导出追溯](exports.json)。

在仓库根目录执行：

```bash
python -m pip install "Pillow>=10,<13"
python scripts/export-brand-icons.py
```

脚本仅执行颜色模式转换、Lanczos 缩放和 PNG / ICO / ICNS 容器编码，不重新绘制图形，也不调用收费生成接口。重新生成原始图像具有随机性；保留认可原图才能复现后续尺寸导出。

| 用途 | 输出 |
| --- | --- |
| 网页品牌 / favicon | `ui/static/assets/icon.png`，256 px |
| PWA | `icon-192.png` / `icon-512.png`，声明 `purpose: any`，没有冒称通过 maskable 安全区验证 |
| iOS 网页快捷方式 | `apple-touch-icon.png`，180 px |
| DLNA 设备图标 | `icon-48.png` / `icon-120.png`，由服务读取相同静态资源 |
| README | `docs/images/icon.png`，256 px |
| Tauri | `ui/icon.png`、RGBA `icons/icon.png`、多尺寸 `icon.ico` 与 `icon.icns` |
| Android | mdpi 至 xxxhdpi 的 `mipmap-*/ic_launcher.png` |
| iOS 原生 | `AppIcon.appiconset/icon-1024.png`，1024 px RGB，无透明通道 |

图标和主题缓存版本为 v126。原始候选未经后处理，平台资源仅作尺寸及格式导出。旧版原图保存在 exp/mascot-2026-11-15/icon-before.png。构建与验证见本次记录，构建不代表已安装。
