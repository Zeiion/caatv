# Mobile App Overrides

This page records interaction requirements for the mobile app. Shared WebView styling follows [DESIGN.md](../../../DESIGN.md); the [master](../MASTER.md) records the native discovery screens separately.

- Native receiver picker remains a platform list, not a branded landing screen.
- Shared `/remote` defaults to dark and supports a saved light theme. Native Android discovery remains dark, and native iOS currently forces dark appearance.
- The receiver chip is the persistent computer-switch entry; browser fallback continues to open “更多”.
- Verify 375px portrait, compact landscape, safe-area bottom inset, reduced motion, Dynamic Type/system font scaling, and 44pt/48dp touch targets before release.

## Compact viewports

- 手表专用模式及圆表开关已移除，小屏与横屏保留“首页 / 遥控 / 投屏 / 更多”的完整入口。
- 小视口允许正常纵向滚动，不能通过缩小文字、隐藏导航或压缩触控目标来强行放入一屏。
- 触控板手势保持独立，不能让移动指针意外切换页面；验证指针取消、页面离开和后台恢复后的按钮释放。
- 旧版本本地偏好不能重新激活已移除的圆表界面。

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
- 播放条固定在底部导航上方并补偿页面底部 padding；平板侧栏布局改为屏幕底部居中。小屏仍使用同一播放上下文，避免遮挡最后一行内容。
- 网页沿用共享暖白与深绿语义令牌；不要把原生发现页的深色硬编码复制到网页。功能图标与位图品牌图标各自保持一致，不以 emoji 代替控件名称。
