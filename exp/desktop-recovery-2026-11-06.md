# CAATV Desktop 服务恢复验证

2026-11-06，北京时间。操作和构建命令见 [result.md](../result.md)。本轮记录单机时延与离散结果，使用表格呈现。

| 场景 | 操作 | 观测 |
| --- | --- | --- |
| 现场启动失败 | 检索 Defender Operational 事件 1116、1117，查询端口和进程 | 01:34 内置服务被隔离，13:02 更新临时文件被隔离。排查时 4545 无监听 |
| 新版遇到真实端口占用 | 用临时 TCP listener 绑定 127.0.0.1:4545，再启动 0.1.37 | 界面显示占用原因，刷新入口的无障碍名称为「重试连接并恢复服务」 |
| 从启动失败手动重试 | `node scripts/test-desktop-recovery.mjs`，模拟启动安全拦截、首次刷新端口冲突、再次刷新成功 | 启动失败无后台重启，连续两次手动刷新分别返回新错误和成功。健康时刷新不重启 |
| 自动与手动重叠 | 用同一脚本模拟两次掉线探测、刷新和重启按钮重叠 | 总计一次重启，恢复后两按钮可用 |
| 状态响应异常与启动超时 | 用同一脚本模拟无效 JSON 对象、子进程退出和持续离线 | 响应无效时保留健康进程，提前退出和超时都显示具体错误 |
| 实机自动恢复 | 21:17:23.259 终止空闲的受管服务 PID 99676，保持 0.1.37 桌面壳运行 | 21:17:30.855 新 PID 34368 建立，约 7.60 秒。随后确认 API 200，4545、46899 监听，DLNA 和 FCast 可用 |
| 数据与防护 | 查询恢复后状态和 Defender 日志 | 14 台配对设备。实时防护开启，构建扫描及启动验证窗口内新增 CAATV 检测为 0 |

现场端口冲突可通过 PowerShell 临时监听复现。应在端口空闲且无正在进行的投屏时运行。

```powershell
$listener = [Net.Sockets.TcpListener]::new([Net.IPAddress]::Loopback, 4545)
$listener.Start()
try {
    Start-Process ./desktop/tauri-shell/src-tauri/target/release/caatv-desktop-shell.exe
    Read-Host '看到服务异常后按 Enter 释放测试端口'
} finally {
    $listener.Stop()
}
# 点击桌面窗口右上角的刷新，再验证以下接口
(Invoke-WebRequest 'http://127.0.0.1:4545/api/desktop-shell').StatusCode
Get-NetTCPConnection -LocalPort 4545,46899 -State Listen
```

桌面自动化可以读取真实窗口，但窗口激活和点击输入失败。实际端口冲突界面、解除冲突后重新打开的启动状态，以及运行中掉线后的恢复状态已观察。端口冲突解除后点击刷新这一步由 JavaScript 行为测试覆盖。7.60 秒测量从发出终止指令到替代进程建立，HTTP 状态随后单独核验。
