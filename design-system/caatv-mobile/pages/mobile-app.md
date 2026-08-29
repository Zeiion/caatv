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
