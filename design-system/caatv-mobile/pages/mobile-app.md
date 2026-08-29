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
- “连接与偏好”提供可持久化的“圆表模式”开关。关闭时恢复完整 Remote；圆表“其他”页必须保留同样清晰的返回完整界面入口。
- 圆表模式使用更大的左右安全边距，即使 WebView 不报告 CSS `shape: round`，关键状态和操作也不能落入物理圆屏裁切区。

## Current playback override

- 用户手动调整网页倍速或字幕后，摘要用明确文字显示“本次手动”，不能只靠高亮色表达状态。
- 覆盖提示放在既有“播放设置”内，说明“倍速和字幕不会被本站默认改回”，不新增页面、弹窗或常驻导航。
- “恢复本站默认”是次级动作，至少 44px 高；请求期间必须禁用并暴露 busy 状态，成功后所有控制端读取同一份共享结果。
- 当前内容的手动意图优先于自动规则；换内容后恢复本站默认，避免一次临时操作永久改变站点偏好。
