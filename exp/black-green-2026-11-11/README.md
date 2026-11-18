# 黑绿主题与本机更新 · 2026-11-11

日期按 Asia/Shanghai。用户先要求覆盖安装，本轮先确认本机 0.1.38 并升级 0.1.39；收到不喜欢橘色和背景不够黑的反馈后，继续改为 0.1.40 并覆盖安装。

## 变化

默认近纯黑背景（OKLCH 12% / 0）、中性深灰面板（18% / 0）、中性白正文、绿色主操作（79% / .17 / 155）。取消界面的橘色强调和偏绿背景；浅色改中性白与深绿。样式和离线缓存 v120，猫咪图标资源维持 v118。

## 验证

- 主题与尺寸 20 组通过，6.59s；正文最低 16.30:1，可见启用主/次按钮最低 7.62:1，未发现横向溢出。
- 资源 15 assets / 4 pages / 2 manifest icons，Desktop 16/16、Mobile 49 组与 Service Worker 回归通过（合计 3.24s）。
- 首轮 Node 主题测试及 Go 链接进程停滞、CPU 几乎不增长，终止本轮精确进程后重试成功；没有足够证据归因于杀毒或依赖。首轮构建日志保留在 build.log，成功日志为 build-retry.log。
- Windows x64 NSIS 0.1.40 构建成功，总计 70.90s，Rust release 阶段 47.80s。
- 隔离 sidecar 验证 1.063s，6 项内嵌资源与源码字节一致，桌面 exe 包含新 sidecar。
- 安装退出码 0；安装态版本 0.1.40；应用已重启，正式 4545 健康接口 200，6 项 HTTP 资源与源码一致，运行 sidecar 哈希与构建一致（2.646s）。
- 使用 computer-use 对真实安装窗口作视觉确认：近黑背景、灰色面板、绿色按钮，界面显示已就绪、服务运行中、DLNA/FCast 可用；保留原有配对数据。不是仅用模拟截图推断安装成功。

安装包 9,626,805 bytes，SHA256 `eb77ab974f910998d6b17e239e3b54ace6e836f6d36e0ec9009453ec00f86556`。路径 `desktop/tauri-shell/src-tauri/target/release/bundle/nsis/CAATV Desktop_0.1.40_x64-setup.exe`。

## 复现与图片映射

```powershell
npm run build:css
node scripts/test-theme.mjs
node scripts/check-assets.mjs
node scripts/verify-desktop-shell.mjs
node scripts/verify-mobile.mjs
node scripts/test-service-worker.mjs
node scripts/capture-doc-screenshots.mjs
$env:CAATV_FORCE_SIDECAR_REBUILD='1'
npm run tauri:build --prefix desktop/tauri-shell
python exp/black-green-2026-11-11/verify-package.py
# 安装包 /S 覆盖安装，并重启 Program Files 中的 CAATV 后：
python exp/black-green-2026-11-11/verify-installed.py
```

`scripts/test-theme.mjs` 以 `scripts/lib/ui-fixture.mjs` 模拟数据与当前页面为输入，输出 `artifacts/theme-review/`，本轮保存到 `theme-review/`。`scripts/capture-doc-screenshots.mjs` 更新 `docs/images/` 的 5 张图，映射见其 screenshots.json。截图保留界面文字，不作为论文图表。原生窗口只在本轮检查，没有保存含本机网络信息的截图到仓库。未重跑全量后端/完整交互回归。本任务不涉及 NSDiff 实验。
