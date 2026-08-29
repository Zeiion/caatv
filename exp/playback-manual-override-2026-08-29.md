# 本次播放手动覆盖

## 用户问题

本站默认原本会在浏览器助手的周期上报中反复下发。用户在 Bilibili 等页面把 1.25× 手动改成 1.5×，或临时关闭字幕后，下一次心跳又会改回默认值；界面看起来像按钮失效，也无法解释是哪个设备改变了设置。

## 语义与优先级

优先级按“用户当前意图 > 自动规则”处理：

1. 保存的本站默认仍用于新内容和新页面。
2. 对带本站默认的浏览器来源执行 `video_speed_down`、`video_speed_reset`、`video_speed_up` 或 `video_captions_toggle` 后，服务端记录当前 `pageId + 完整 URL` 的手动覆盖。
3. 覆盖期间助手响应省略 `playbackRule`，所以不会继续应用倍速 / 字幕默认；Remote、Desktop、Host 都从共享 `playbackRuleOverridden` 看到“本次手动”。
4. 任一控制端点击“恢复本站默认”后清理覆盖与自动化指纹，当前规则可立即再次下发。
5. URL 变化、覆盖超过 2 小时、规则保存 / 删除或 Host 配置导入都会清理旧运行态。快进、清晰度、音量和全屏不会改变规则优先级。

覆盖只存在内存，不写入站点偏好；它表达的是本次播放意图，不是新的长期配置。多设备共享状态，但没有所有者和抢占锁。

## 界面决策

- 不增加页面或导航，把状态放入现有播放设置。
- 摘要显示“本次手动”，展开后显示原因和“恢复本站默认”。
- Remote / Desktop 延续 `#0B0B0C` 黑色与灰蓝主色，Host 复用既有冷蓝语义色。
- 恢复按钮最小 44px；请求期间设置 `disabled` 和 `aria-busy`，状态不只依赖颜色。

## 可复现命令

```powershell
cd C:\Users\Zeiion\Documents\Code\ai\caatv
go test ./internal/app -run 'TestManualPlaybackSettingOverridesRuleForCurrentBrowserContent|TestPlaybackRuleAPIAndBrowserHelperResponse|TestAutomaticActionMergesPageAndWindowEffectsAndPreservesPartialFailure' -count=1 -v
go test -count=1 ./...
npm run build:css
npm run mobile:verify
npm run tauri:build
```

## 验收数据来源

- `internal/app/playback_rules_test.go`：手动覆盖、恢复、字幕覆盖和下一 URL 自动恢复。
- `scripts/verify-mobile.mjs`：服务端路由 / 状态字段及 Remote、Desktop、Host 控件和 v61 缓存契约。
- 2026-08-29 本地服务 `127.0.0.1:4552`：模拟 Bilibili 页面助手心跳并在 Desktop / Host 执行共享状态闭环。

## 后续功能候选

- 在“本次手动”内增加一键临时预设，如 1×、1.25×、1.5×，仍不写入本站默认。
- 支持“仅本集关闭自动全屏 / 自动移屏”，沿用相同内容级覆盖模型。
- 为自动规则与手动操作记录紧凑时间线，必要时提供安全撤销，但撤销前必须确认当前值仍是 CAATV 设置的值。
- 当多个站点规则、场景规则和设备偏好同时存在时，展示最终生效值与覆盖来源，而不是静默选择一条。

本实验不包含论文模型指标，也没有适合绘图的数值关系，因此不生成无意义图表；最终构建、安装和运行结果记录在根目录 `result.md`。
