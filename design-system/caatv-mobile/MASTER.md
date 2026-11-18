# CAATV Mobile Design System

本文件维护移动交互原则及原生发现页的当前边界。共享 `/remote` 网页的视觉以 [DESIGN.md](../../DESIGN.md) 和 `ui/static/assets/design-system.css` 为准，默认暗色并支持切换浅色。手表专用模式已退出当前产品。

## Design read

客厅场景下用于发现电脑、投屏和遥控的工具型移动界面；采用接近 iOS/Android 系统媒体遥控器的中性视觉，优先保证单手操作、状态可读和低干扰。

## Product principles

1. 状态先于品牌：当前电脑、连接状态和正在播放永远比品牌宣言更重要。
2. 一个界面只保留一个主动作；说明只在失败、权限或首次配对时出现。
3. 原生设备发现页遵循平台列表、Section、刷新和返回模式；共享 WebView 使用同一信息层级，不模拟营销页。
4. 自动重连不能覆盖用户主动选择，导航不能因轮询或状态刷新跳转。
5. 播放自动化默认关闭并收进来源的渐进设置；发生后必须在原播放上下文说明原因、影响范围和撤销入口。任何手动播放、音量或焦点操作优先，自动规则不得抢回控制。
6. 共享待播默认自动保存，不让用户额外管理草稿；“重启后保留”必须来自真实写入结果，失败时在原队列上下文降级为“暂未保存”，不能静默承诺。
7. 后台轮询只更新真实变化的区域，不得重建无变化的列表、折叠用户正在查看的内容或夺走焦点与滚动位置；低频管理列表默认渐进收起，执行动作期间暂停该区域刷新。
8. 关屏、睡眠、重启、关机和定时电源任务必须使用可中断的持续按住确认；短按、移出、抬手、指针取消或弹层关闭都不得执行。每个关屏入口附近必须同时提供无需确认的“打开屏幕”，并明确睡眠与关屏的恢复方式不同。

## Visual tokens

以下值描述当前原生实现，WebView 主题由共享网页控制。Android 以 `mobile/android/app/src/main/java/com/zeiion/caatv/mobile/MainActivity.kt` 为准；iOS 使用系统语义色，但 `CAATVMobileApp.swift` 当前强制 `.dark`，尚未跟随系统外观。

| Token | Native Android | Native iOS |
| --- | --- | --- |
| Background | `#101012` | `systemBackground` in dark appearance |
| Surface | `#1C1C1E` | `secondarySystemGroupedBackground` |
| Border | `#38383A` | system grouped list separators |
| Text | `#F5F5F7` | `label` |
| Secondary text | `#A1A1AA` | `secondaryLabel` |
| Action | `#32D583` | `systemGreen` |
| Action ink | `#071B11` | high-contrast system foreground |
| Connected | `#32D583` | `systemGreen` |
| Destructive | `#FF453A` | `systemRed` |

- System font only; no downloaded display font.
- 4/8 spacing rhythm. Content gutter 16–20; section spacing 24; control gap 8–12.
- Radius 8–16 by hierarchy. No 20–30px card stack, gradient blob, glow, or ornamental glass.
- Border separates adjacent dark surfaces; shadow only for transient toast/modal.

## Components and interaction

- iOS touch target at least 44pt; Android at least 48dp; WebView primary controls at least 44 CSS px.
- Bottom navigation has four destinations maximum, sits on the safe-area edge, and uses one consistent outline icon family.
- Playing screen: source/status, title, progress, transport, then secondary actions. It must fit on a small phone without a decorative hero.
- Native system media controls mirror only the selected source's real capabilities. Never expose a seek bar for live/unknown-duration content or a next/previous action without a real queue, episode list, or media-session capability.
- Chapter navigation appears only when the current player exposes at least two real timed chapter cues. Keep it collapsed beside episode navigation, show title plus time range, mark the active chapter with text and `aria-current`, and never infer chapters from headings or descriptions.
- Queue-wide transforms stay inside the existing queue playback/settings context and appear only when applicable. Explain the exact scope before execution, keep current playback untouched, make the result visible to every controller, and provide one exact shared undo; never require drag as the only way to reorder. Persist the resulting queue automatically, expose the real saved/degraded state in the same compact context, restore only valid items after restart, and never restore an obsolete undo snapshot.
- Per-site playback automation stays inside the existing collapsed source settings. Automatic audio focus requires one unambiguous media-session match, preserves a restorable snapshot, yields to manual changes, and exposes one semantic 44px undo button in recent automatic actions; never add a new navigation destination for it.
- Persistent now playing: when full playback controls are outside the current destination, show one compact bar above the bottom navigation. It contains one title, one source/status line, a thin progress indicator, and one play/pause control. Tapping the copy opens the existing full control surface; never create a second playback page.
- Hide the compact bar when the current page already exposes the same full controls. Reserve scroll padding for fixed bars and the system safe area. Small viewports retain the complete shared remote; there is no separate watch mode.
- Device rows: connected dot, device name, address, optional “上次连接”; the first discovered row is never styled as implicitly selected.
- Press feedback changes color/opacity/ripple without moving layout. Reduced motion removes non-essential transitions.
- Functional icons use consistent SVG, SF Symbols, or Android vector/platform primitives with accessible names. The product identity uses the generated raster brand icon; do not confuse it with the functional icon family. No emoji as structural controls.

## Copy

- Use direct labels: “选择电脑”“正在播放”“连接”“刷新”.
- Avoid English overlines, greetings, slogans, “想做什么” prompts, repeated explanations, and generic “高级体验” wording.
- Error text states the problem and recovery action near the failed control.

## Anti-patterns

- Purple/pink gradient, glowing blobs, bento cards for every action.
- Oversized 34–48px mobile headings that push P0 controls below the fold.
- Floating pill navigation with heavy blur/shadow.
- Large floating mini-player cards, duplicate transports on the same screen, or a compact bar that obscures the final list row.
- Mixing text glyphs, emoji and vectors at the same icon level.
- Color-only online/offline indication, sub-44pt controls, or placeholder-only form labels.
