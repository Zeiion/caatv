# Windows 应用管理安全实验（2026-08-29）

## 目标

允许手机、Desktop 和 Host 在沙发场景关闭电脑上的窗口应用，但不把 CAATV 变成可任意终止后台服务的远程任务管理器。

## 安全设计

- 只枚举有标题且可见的顶层窗口，再按 PID 聚合；普通后台服务不进入列表。
- 执行动作前重新枚举并校验 PID、进程名和可见窗口，降低 PID 复用或伪造请求风险。
- 正常关闭向目标的全部可见窗口发送 `WM_CLOSE`，应用仍可显示保存确认。
- 强制结束要求 API `confirm=true`，界面再次确认并明确未保存内容可能丢失。
- CAATV 服务、桌面壳、Explorer、Windows 系统关键进程和部分系统宿主始终受保护。

## 可复现命令

```powershell
cd C:\Users\Zeiion\Documents\Code\ai\caatv
$env:CAATV_APPLICATION_MANAGER_INTEGRATION='1'
$env:CAATV_APPLICATION_MANAGER_CONTROL_INTEGRATION='1'
go test -count=1 -run 'TestRunningApplicationsLiveEnumeration|TestControlApplicationLiveCloseAndForce' -v ./internal/control
go test ./... -count=1
npm run build:css
npm run mobile:verify
```

## 结果

| 检查 | 结果 |
| --- | --- |
| 真实窗口枚举 | 通过；本轮识别 14 个窗口应用，CAATV Desktop、Explorer 与系统宿主被标记为保护对象 |
| 正常关闭 | 通过；隔离 WinForms 测试窗口收到 `WM_CLOSE` 后退出 |
| 强制结束 | 通过；仅第二个隔离测试窗口经 PID + 进程名复核后被终止 |
| 用户现有应用 | 未关闭、未修改 |
| 控制集成测试 | 0.46s，通过 |
| Go 全量测试 | 全部通过；启用真实集成环境变量时 `internal/control` 5.074s |
| 前端契约 | 19 组通过；Remote 45、Desktop 26、Host 19 |

## 边界

- 同一进程拥有多个可见窗口时，正常关闭会请求关闭该进程的全部窗口；界面显示窗口数并在执行前确认。
- `WM_CLOSE` 只代表请求已经发送。应用无响应或弹出保存确认时仍会留在列表，用户需完成保存流程或明确选择强制结束。
- 不支持结束服务、驱动和无窗口后台进程，这是刻意的安全边界。
