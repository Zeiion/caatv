# 截图与品牌资源维护

README 展示当前源码的真实浏览器渲染。固定示例数据用于让界面状态可重复，并避免泄露使用者信息；它不能证明 Windows 系统动作、真实投屏客户端或原生手机已通过验收。

## 重新生成界面截图

从仓库根目录执行：

```bash
npm ci
npx playwright install chromium
npm run docs:screenshots
```

脚本入口为 `scripts/capture-doc-screenshots.mjs`，共享示例数据位于 `scripts/lib/ui-fixture.mjs`。脚本启动临时本机服务，提供当前 `ui/static/` 页面和可控 API 响应，通过 Playwright 渲染，再将输出写入 `docs/images/`。不需要启动真实 Go 服务或操作电脑硬件。

| 输出 | 页面与目的 |
| --- | --- |
| `images/remote-home.png` | `/remote`，已连接状态下的手机首页 |
| `images/remote-controls.png` | `/remote` 的遥控视图，触控和输入 |
| `images/remote-pairing.png` | `/remote`，未配对页面与品牌图标 |
| `images/receiver-desktop.png` | `/desktop`，大屏接收就绪态 |
| `images/host-console.png` | `/host`，电脑管理工具 |
| `images/screenshots.json` | 生成过程、图片尺寸与校验信息，以文件实际内容为准 |

更新后人工查看所有图片：文字清晰、不溢出，没有加载中状态、错误浮层或私人数据；同时检查 README 中的图片描述仍准确。手机与桌面图使用各自真实视口，不通过拉伸截图伪造布局。字体和浏览器版本可能影响像素结果，因此保留生成元数据；校验值相同不是功能验收条件。

当前手机视口为 390 × 844，桌面视口为 1440 × 960；Host 采用完整页面截图，因此图片高度可以超过视口。实际像素尺寸以 `images/screenshots.json` 为准。触控板说明与底部导航应同时可见，不能通过裁图掩盖被遮挡的控件。

功能回归仍运行 `npm run test:ui`，结果默认写入 `artifacts/ui-review/`。文档截图负责说明产品形态，回归报告负责说明实际执行的断言，二者分别记录。

## 图标来源与导出

品牌图标的原始生成位图为 `brand/icon-master.png`，提示词为 `brand/icon-prompt.txt`。本次生成请求指定 image-2，使用内置图像生成工具；服务返回未包含可独立核验的模型 ID，因此不把请求的模型名称当作已确认的运行元数据。

`scripts/export-brand-icons.py` 从原始位图导出 Web、桌面与文档所需尺寸，README 使用 `images/icon.png`。修改图标时保留原图、提示词与导出脚本，统一重新导出；不要只替换 README 图片而留下过期的应用图标。图标是生成的品牌素材，界面截图来自实际页面渲染。

导出需要 Python 与 Pillow 10+，从仓库根目录运行 `python scripts/export-brand-icons.py`。`brand/exports.json` 保存源图校验值、Pillow 版本和每个派生产物的路径与 SHA-256。该步骤仅做缩放、色彩模式转换及 PNG / ICO / ICNS 编码，不重新生成或绘制图像。

新增用于论文或演示的绘图时，按项目要求在 `exp/` 记录脚本、输入数据与输出图片，保留带文字和不带文字两个版本。产品界面截图应保留界面文字，不通过后期改字改变软件实际行为。
