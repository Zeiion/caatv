# CAATV Mobile UI 去 AI 化验收（2026-08-29）

## 设计判断

重构前 390×844 页面同时使用紫色渐变、30px 大圆角 Now Playing hero、悬浮胶囊底栏、英文 overline、发光状态色和 112px 动作卡。信息层级像展示型生成模板，不像客厅里频繁使用的遥控工具。

联网筛选后安装 `nextlevelbuilder/ui-ux-pro-max-skill`。自动设计系统第一次误判为营销 Hero + 红蓝配色，第二次仍返回落地页结构，因此未直接采用生成结果；只保留其可验证规则，并人工校准为 `design-system/caatv-mobile/MASTER.md`。

## 最终方向

- 中性系统黑 / 灰，`#0A84FF` 单一动作色，`#32D583` 仅表示连接成功。
- 系统字体；手机主标题 25–28px，不使用展示字体或英文装饰标题。
- 8px 间距节奏、8–16px 圆角、1px 分隔；阴影只给临时 toast。
- 播放控制、快捷动作和列表压缩到实际任务所需密度；底栏贴安全区，不再悬浮。
- Android 设备页为 48dp 列表控件 + ripple；iOS 为原生 NavigationStack / List / Section + SF Symbols。
- 共享 WebView 的动作图标统一为内联 SVG；状态点旁始终有文字，不只依赖颜色。

## 浏览器实测

| 场景 | 结果 |
| --- | --- |
| 配对页 390×844 | 直接展示“连接电脑”、设备、两个有标签输入框和单一连接动作；无英文 overline / 渐变 / 光斑 |
| 首页 375×812 | `scrollWidth=375`，无横向溢出；所有可见 button 高度 ≥44px |
| 投屏页 375×812 | 无横向溢出；所有可见 button 高度 ≥44px |
| 遥控横屏 812×375 | 无横向溢出；侧栏右边界 90px，header 左边界 106px，page 左边界 111px，不再互相遮挡 |
| 正式安装版 390×844 | v34 CSS / JS 生效；无横向溢出；可见 button 小于 44px 的数量为 0；console warning/error 为 0 |
| 文字对比度 | 主文字 / surface 15.63:1，次要文字 / background 9.54:1，蓝色动作 / background 5.39:1；均高于普通文字 4.5:1 |
| Reduced motion | CSS `prefers-reduced-motion: reduce` 回退存在并纳入静态 contract；当前浏览器系统偏好为 false，未伪装成真实开启测试 |

## 方向键二次修正

v34 的方向键虽然满足触控尺寸，但五个厚重方块更像九宫格功能面板。v36 改为一体式圆形 D-pad：圆盘承担方向分区，四个 chevron 只表达方向，蓝色中心键承担“确定”主动作。色板继续使用中性黑灰、`#0A84FF` 和连接绿，没有新增紫色。

| 场景 | 结果 |
| --- | --- |
| 390×844 正式安装版 | 300px 圆盘和顶部返回 / 主页 / 窗口完整显示；五个方向具有独立中文 accessibility name |
| 320×568 正式安装版 | 触发短屏规则，圆盘缩至 210px；五个控制区仍不小于 64px，底部方向键不再被导航覆盖 |
| 缓存 | `remote-v2.css/js?v=36` 与 `caatv-shell-v36` 同步生效 |

## 平台边界

当前 Windows 没有 Android SDK/JDK，也不能运行 Xcode，因此 Android ripple / 48dp 与 iOS Dynamic Type / 系统 light-dark appearance 为源码 contract 验证，不是模拟器或真机视觉通过。下一次真机验收需重点检查最大字号、iPhone 横屏安全区、Android 字体缩放和系统深浅色切换。
