# Mobile App Overrides

This page uses the master design system without visual overrides.

- Native receiver picker remains a platform list, not a branded landing screen.
- Shared `/remote` stays dark to match the full-screen receiver context, while native iOS discovery follows system light/dark appearance.
- The receiver chip is the persistent computer-switch entry; browser fallback continues to open “更多”.
- Verify 375px portrait, compact landscape, safe-area bottom inset, reduced motion, Dynamic Type/system font scaling, and 44pt/48dp touch targets before release.

## Watch remote

- At watch-class viewports (about 450×500 CSS px or smaller), replace phone-level navigation with three essentials: 鼠标、控制器、其他。
- Keep pointer movement gestures isolated from horizontal page switching. Header and pagination regions may switch pages by swipe; visible 44×44px page buttons are always available as the non-gesture alternative.
- Reserve round-screen and system safe areas on every edge. The status header, primary controls, and page switcher must fit without document scrolling.
- Reuse the existing dark tokens and outline SVG language. Do not introduce a separate wearable color palette, miniature text-only links, or icon targets smaller than 44px.
- “连接与偏好”提供默认关闭、可持久化的“圆表模式”开关；只有本机显式开启后才在 451×500 以下视口使用基础遥控。普通手机必须说明生效范围，圆表小屏显示“使用中”；关闭时恢复完整 Remote，圆表“其他”页必须保留同样清晰的返回完整界面入口。
- 圆表模式使用更大的左右安全边距，即使 WebView 不报告 CSS `shape: round`，关键状态和操作也不能落入物理圆屏裁切区。

## Current playback override

- 用户手动调整网页倍速或字幕后，摘要用明确文字显示“本次手动”，不能只靠高亮色表达状态。
- 覆盖提示放在既有“播放设置”内，说明“倍速和字幕不会被本站默认改回”，不新增页面、弹窗或常驻导航。
- “恢复本站默认”是次级动作，至少 44px 高；请求期间必须禁用并暴露 busy 状态，成功后所有控制端读取同一份共享结果。
- 当前内容的手动意图优先于自动规则；换内容后恢复本站默认，避免一次临时操作永久改变站点偏好。

## Persistent current playback

- 用户显式点选网页或系统媒体来源后，该来源持续拥有完整控制卡、紧凑播放条和播放定时目标；只有再次选择或来源失效时才回到自动判定。标题、进度、音量与可用动作都取自同一来源，不支持的动作保持语义化禁用。
- Bilibili Cast 有可用画质元数据时，在当前播放卡内显示原生清晰度选择器和“当前实际”档位；按接口返回顺序从高到低呈现，不把请求档误写成实际档。换流期间禁用选择器并反馈 busy，会员或片源降级必须用文字说明实际结果。
- 当前 Cast 的“声音去向”固定属于播放管理卡，不藏到设置，也不因只有一个输出、HTML5 降级或 mpv 不可用而消失。不可切换时保留 disabled 原生选择器并就地解释原因；可切换时显示实际扬声器，异步状态不得造成布局跳动。
- 用户离开完整播放页后，在底部导航上方保留一条 64px 左右的紧凑播放条；只展示标题、来源 / 状态、可用时的进度和一个播放 / 暂停动作。
- 点击标题区域回到已有完整控制：CAATV Cast 回首页，网页播放器 / 前台视频 / 系统媒体会话回“遥控 > 智能”。当前页已经展示完整控制时必须隐藏，避免同屏重复。
- 多个浏览器标签或系统媒体会话用文字显示来源数量；条内仍只控制当前选中或正在播放的来源，不以一次动作抢占其它内容。
- 播放条固定在底部导航上方并补偿页面底部 padding；平板侧栏布局改为屏幕底部居中。圆表模式保持专用界面，不叠加手机播放条。
- 保持 `#0B0B0C`、`#1C1C1E` 和 `#32D583` 黑绿原色调；不使用蓝紫色、渐变、封面大卡或 emoji 图标。
