# CAATV Desktop 启动恢复记录（2026-09-08）

## 现象与结论

现象是 CAATV 开机不再自动启动，手动打开时用户也看不到可用界面。安装版 `0.1.29`、两个快捷方式和用户状态均完好，直接故障点是当前用户的 Windows `Run` 开机启动项缺失。恢复启动项并启动安装版后，原生窗口、sidecar、接收端口和 HTTP API 均恢复正常。

## 只读诊断

```powershell
$exe = 'C:\Program Files\CAATV Desktop\caatv-desktop-shell.exe'
Get-Item -LiteralPath $exe | Select-Object FullName, Length, VersionInfo
Get-Process caatv-desktop-shell, caatv-server -ErrorAction SilentlyContinue
Get-NetTCPConnection -State Listen -ErrorAction SilentlyContinue |
  Where-Object LocalPort -in 4545, 46899 |
  Select-Object LocalAddress, LocalPort, OwningProcess
Get-ItemProperty -LiteralPath 'HKCU:\Software\Microsoft\Windows\CurrentVersion\Run' |
  Select-Object -ExpandProperty 'CAATV Desktop' -ErrorAction SilentlyContinue
```

## 恢复命令

```powershell
$exe = 'C:\Program Files\CAATV Desktop\caatv-desktop-shell.exe'
Start-Process -FilePath $exe
New-ItemProperty `
  -LiteralPath 'HKCU:\Software\Microsoft\Windows\CurrentVersion\Run' `
  -Name 'CAATV Desktop' `
  -PropertyType String `
  -Value ('"' + $exe + '"') `
  -Force
```

该操作仅恢复当前用户的开机启动入口，不需要管理员权限，也没有修改 Windows 安全中心设置。

## 验证结果

| 检查项 | 结果 |
| --- | --- |
| 安装文件 | `C:\Program Files\CAATV Desktop\caatv-desktop-shell.exe`，文件/产品版本均为 `0.1.29` |
| 原生窗口 | `CAATV Desktop` 窗口已显示；可访问性树可读，窗口可激活 |
| 页面状态 | “服务运行中”“本机接收已就绪”“DLNA 与 FCast 后台可用” |
| 本地 API | `GET http://127.0.0.1:4545/api/desktop-shell` 返回 `200`，响应 3407 bytes |
| 监听端口 | 4545、46899 均由 CAATV sidecar 监听 |
| 自启动 | `HKCU\Software\Microsoft\Windows\CurrentVersion\Run\CAATV Desktop` 已恢复为带引号的安装路径 |
| Windows 禁用状态 | 当前用户与本机 `StartupApproved\Run` 均无 CAATV 禁用记录 |
| 用户数据 | 12 台配对设备、13 条播放历史、1 条队列内容仍在 |

## 说明

没有为了测试而重启或注销电脑。开机自启动是否在真实的下一次登录中触发，只能在下一次登录时最终观察；当前已验证注册值有效、目标存在，且执行同一目标能够完整拉起 UI 和后台服务。

日志文件约 254,809,248 bytes，但最后一段历史日志显示此前服务正常退出/运行，没有指向本次无法启动的错误。本轮保留原始日志；后续可以单独增加滚动与保留上限，避免长期增长。
