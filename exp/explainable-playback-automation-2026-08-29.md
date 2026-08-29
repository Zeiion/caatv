# 可解释自动播放规则实验（2026-08-29）

## 问题

CAATV 已能按站点恢复倍速、字幕、目标显示器和播放器全屏，但自动化若没有反馈，用户看到窗口突然移动或播放器突然全屏时只会觉得电脑“自己动了”。简单展示“规则已应用”仍不够，因为页面级倍速 / 字幕与 Windows 窗口级移屏 / 全屏可能只完成一部分。

## 本轮方案

- 服务端维护最多 12 条内存态 `AutomaticAction`，记录站点、页面、规则标签、时间、原因、实际效果和错误。
- 浏览器助手只在倍速值或字幕状态确实改变时随下一次上报发送 `ruleApplication`；服务端必须同时匹配规范化站点和当前规则 `updatedAt` 才接受。
- Windows 自动化返回已经完成的逐项效果。移屏成功、全屏失败会保留“移到 E2”并显示失败原因；相同页面和规则的后续成功结果合并到同一条记录。
- Remote、Desktop 与 Host 共用相同信息模型，只在现有播放设置里渐进展开最近两条；五分钟内在摘要显示“刚刚自动调整”或“自动设置未完成”。
- 未配对的远程 Bootstrap 不返回自动操作，避免泄露网页标题与操作历史；Host 本机和已配对控制端可见。

## 交互取舍

没有给每条记录增加“撤销”按钮。倍速与字幕可以恢复，但窗口移动和全屏是共享桌面状态；自动动作发生后用户可能又手动调整，盲目撤销会覆盖更晚的真实意图。当前安全恢复路径是播放设置紧邻的“清除本站默认”，历史负责解释而不伪装成可靠事务回滚。

视觉继续使用 Remote / Desktop 原有纯黑、灰色 surface、蓝色主操作和绿色在线状态。记录使用“已自动完成 / 部分完成 / 未执行”文字，避免只靠颜色表达；按钮与选择框保持至少 44px。

## 可复现命令

```powershell
go test ./internal/app -run 'TestPlaybackRuleAPIAndBrowserHelperResponse|TestPlaybackRuleAutomationMovesAndFullscreensMatchingWindow|TestAutomaticActionMergesPageAndWindowEffectsAndPreservesPartialFailure' -count=1 -v
go test ./...
npm run build:css
npm run mobile:verify
npm run tauri:build
```

## 验收结论

- 合并键使用 `site + pageId + ruleUpdatedAt`，同一规则的助手回执和 Windows 自动化不会拆成多条噪声记录。
- 375×812 Host、812×375 Remote、1280×720 Desktop 均无横向滚动；长应用标题和日志路径会自然换行。
- Remote / Desktop 背景实测为 `rgb(11, 11, 12)`；三端播放设置内的新控件最小高度 44px。
- Bilibili 验收记录显示“倍速设为 1.25× · 开启字幕 / 根据 Bilibili 的本站默认”，能直接回答“刚才发生了什么、为什么”。

## 后续高价值方向

1. 规则冲突检测：全局屏幕偏好、站点规则和临时会话选择同时存在时，预先显示优先级与被覆盖项。
2. 安全可撤销动作：只对仍保持自动化写入值、且没有后续用户修改的倍速 / 字幕提供限时撤销；窗口状态继续不做盲撤销。
3. 自动化静默窗口：支持“本次播放不再自动调整”，而不是要求用户永久删除站点默认。
4. 历史筛选：当记录超过当前两条摘要需求后，在 Host Console 提供按站点 / 失败状态筛选，不污染手机主流程。
5. 从记录回看规则：点击失败记录直接定位到对应站点规则，并把不可用显示器或失效页面作为具体修复建议。
