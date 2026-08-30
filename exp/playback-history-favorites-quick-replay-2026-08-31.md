# 播放历史、收藏与快速重播（2026-08-31）

## 目标与现状

服务端已有最近 24 条投屏历史、48 条收藏、续播位置、单项删除与清空接口。`RememberCastHistory` 会用 URL 生成稳定 ID；同一内容再次播放时不会新增重复行，而是移到顶部、更新时间并累计 `count`。收藏也按 URL 去重。

本轮缺口在界面：Remote 的历史藏在投屏表单下，播放控制页没有最近内容；删除和清空接口没有可见入口。Desktop 媒体库同样只能播放，不能管理记录。

## 实现

- Remote 首页在 CAATV Cast、网页播放器或 Windows 系统媒体正在播放时，均在完整播放控制下方显示“快速重播”。
- 快速重播先合并收藏和历史，再按 URL 去重；收藏优先显示，CAATV Cast 当前 URL 从卡片中排除，最多显示 4 条。
- 手机使用两列 16:8.6 缩略卡。数据没有海报字段，因此使用本地 CSS 图形封面与统一 SVG 播放图标，避免虚构远端图片或额外网络请求。
- 一次点击卡片即可从续播点继续；记录显示“播放 N 次”和续播时间。“更多”提供从头播放、接着播放、加入队列、收藏 / 移除收藏、删除记录。
- 收藏和历史列表分别提供“清空收藏 / 清空记录”。批量清空与单项删除均二次确认，并明确两类数据互不删除。
- Desktop 当前播放区和媒体库同步上述入口；快速重播在宽屏两列、窄屏单列。
- static 资源缓存升级到 v105。

## 交互取舍

- 高频的“继续 / 再播”是整张大卡，低频管理收进 44px“更多”，减少触控板和手机误触。
- 没把“清空”放在播放控制卡旁边，避免破坏性操作贴近高频播放；用户点“全部”进入投屏 / 媒体库后再清空。
- 不使用滑动删除。所有管理都有可见按钮和键盘路径；破坏性操作使用文字和确认，不只依赖红色。
- 卡片、更多和清空按钮均满足至少 44px，按压只改变透明度，不移动布局；保留 reduced-motion 规则。

## 可复现命令

```powershell
cd C:\Users\Zeiion\Documents\Code\ai\caatv
node --check ui/static/assets/remote-v2.js
node --check ui/static/assets/desktop-v2.js
node scripts/verify-mobile.mjs
go test -count=1 ./internal/app -run 'TestCast(History|Favorites)' -v
go test -count=1 ./internal/store -run 'Cast(History|Favorite|Progress)' -v
go test -count=1 ./...
```

实页测试使用源码服务：

```powershell
go run ./cmd/caatv-server -addr 127.0.0.1:4556 -data-dir .tmp/history-ui-qa -assets-dir ui
```

## 结果

| 检查 | 结果 |
| --- | --- |
| 历史 / 收藏接口 | 3 项 app 定向测试通过；重复 URL 累计次数、删除、清空、保存收藏、移除收藏均通过。 |
| 续播继承 | store 定向测试通过；收藏继承历史续播点。 |
| 前端契约 | 50 组通过；Remote JS 203 项、CSS 61 项、Desktop JS 144 项、CSS 44 项；两份 JavaScript 语法通过。 |
| Go 全量 | 通过；`cmd/caatv-server` 0.346s、`internal/app` 3.256s、`internal/control` 0.262s、`internal/store` 0.314s。 |
| Remote 竖屏 | 375×812：文档宽 360 / 视口 375；3 张去重卡；主卡 160×156px，“更多”44×44px；长标题截断，无横向溢出。 |
| Remote 横屏 | 812×375：文档宽 797 / 视口 812；两列各 319.5px；“更多”44×44px，无横向溢出。 |
| Remote 管理 | 收藏和历史各有 84×44px 清空入口；历史菜单包含从头、接着播放、队尾、收藏、删除，无控制台 warning / error。 |
| Desktop | 1280×800：文档宽等于视口；3 条去重记录，两列各 446.5px；主动作 393×60px、更多 52×60px；清空入口 88×44px，无控制台 warning / error。 |

## 边界

- 当前持久化模型没有封面 / 海报字段，缩略卡使用稳定的本地图形封面。若未来来源可提供可信海报 URL，可扩展历史模型并在保留占位尺寸的前提下懒加载。
- 本轮历史针对 CAATV 投屏内容；Windows GSMTC 与网页助手的当前会话继续作为播放控制来源，但不会写入投屏历史，以免把无法可靠重开的临时会话伪装成可重播记录。
