# 多内容独立音量实验（2026-08-29）

## 目标

验证 CAATV 能同时控制 Windows 原生播放器应用音量和单个浏览器标签页音量，并在 PlayBridge、Chrome、Bilibili 等多个来源并存时不回退到抢占式的系统总音量。

## 架构

- 原生播放器层：在默认播放设备上激活 `IAudioSessionManager2`，枚举 `IAudioSessionEnumerator`，从 `IAudioSessionControl2` 取得进程 ID，再通过 `ISimpleAudioVolume` 读取或写入会话音量与静音状态。
- 媒体会话层：继续使用 GSMTC 提供标题、播放状态和应用标识；将应用标识、进程名与 Core Audio 会话做规范化匹配。
- 浏览器页面层：浏览器助手按独立 `pageId` 上报媒体元素音量，并通过 `set_volume` 只修改目标标签的 `video` / `audio`。
- 交互层：来源卡片显示精确百分比与静音按钮，文案区分“网页音量”和“应用音量”；系统总音量仍保留为兜底控制，不冒充独立来源音量。

## 复现命令

```powershell
cd C:\Users\Zeiion\Documents\Code\ai\caatv
npm run build:css
node --check ui/static/assets/remote-v2.js
node --check ui/static/assets/desktop-v2.js
node --check ui/static/assets/host.js
node --check ui/static/assets/cast-helper.js
npm run mobile:verify
go test ./... -count=1
```

## 结果

| 实验 | 输入 | 结果 |
| --- | --- | --- |
| Core Audio 枚举 | 本机默认播放设备 | 识别 PlayBridge、Chrome 和游戏音频会话；完整枚举约 684ms |
| GSMTC / 音频关联 | `com.playbridge.playbridgeDesktop` 对 `playbridge_desktop` | 规范化后正确关联，返回应用音量 100% 与真实进程名 |
| 应用音量写回 | Chrome 当前值 100% | 精确写回 100% 成功，未改变其他应用与系统总音量 |
| 标签页精确音量 | 浏览器助手目标页 35% | 目标页 35% → 57% 成功，再恢复为 35%；回报状态同步更新 |
| 手机 375×812 | Chrome 来源卡 | 音量条与静音按钮均为 44px 触控区域，无横向溢出 |
| Host 375×812 | PlayBridge 与 Chrome 两个原生来源 | 两套独立控件正常换行，无横向溢出 |
| Desktop 1280×900 | 两个原生来源与一个 Bilibili 网页来源 | 同时显示应用音量与网页音量，黑灰蓝视觉保持，无横向溢出 |

## 解释与边界

浏览器标签页和 Windows 应用不是同一层级。网页音量只改变目标媒体元素，适合同时打开多个 Bilibili / 抖音标签；应用音量会改变该播放器进程的 Core Audio 会话，例如 Chrome 的多个音频会话可能共同变化。界面明确标出层级，使用户知道动作会影响“一页”还是“整个应用”。

Core Audio 会话只有在应用创建音频流后才存在，因此尚未播放过声音的应用可能只出现在 GSMTC 列表而没有音量条。应用开始输出音频并刷新后即可控制。下一轮可以增加可选的音量聚焦规则，但自动降低其他来源必须展示触发原因并提供撤销，不能默认制造新的抢占行为。

参考实现依据：Microsoft `IAudioSessionManager2`、`IAudioSessionEnumerator`、`IAudioSessionControl2::GetProcessId` 与 `IMMDevice::Activate` 官方文档。
