# 小猫图标暖色重绘（2026-09-08）

## 调整

- 根据实机视觉反馈移除绿色猫本体。新图标使用深黑背景、暖白猫脸、橘色耳朵与鼻子、深棕五官。
- 重做脸型、额头色块、眼睛高光与胡须；在 16px 安装态关联图标中仍能辨认出猫脸。
- 同步 Web / PWA SVG、Desktop UI SVG、Windows PNG / ICO；static v107、Desktop 0.1.31。

## 可复现命令与结果

```powershell
node scripts/verify-desktop-shell.mjs
node scripts/verify-mobile.mjs
cargo test --manifest-path desktop/tauri-shell/src-tauri/Cargo.toml
cd desktop/tauri-shell
npm run tauri:build
```

| 检查 | 结果 |
| --- | --- |
| Desktop 契约 | 17/17 通过 |
| Web / Mobile 契约 | 50 组通过；Remote / Desktop 图标引用已加入契约 |
| Rust | 2/2 通过，增量编译 4.13 秒 |
| PNG | 256×256 RGBA；SHA-256 `A9E682CA89C2C85BBDF335131F14079EE59761BD9573ADC2D4A60368C3E3C626` |
| ICO | 16/24/32/48/64/128/256 七档；SHA-256 `BFE4184EDABD2061AFBAF5C1862CE3937E4DE35FF8E1B614EAA64FB01621D69B` |
| SVG | SHA-256 `9B5DD9E4790B5ABF9794CE66407BC3379046694AFA496EF1789CE10811DD6355` |
| Desktop 构建 | 0.1.31 release / NSIS 通过；release 阶段 25.28 秒 |
| NSIS | 9,247,134 bytes；SHA-256 `1EA49BA001F4F06F430464568F39C3C7C00A2075BC28C860E0E16F0825EC9523` |
| Defender 扫描 | release 目录自定义扫描完成；最近 10 分钟无新增检测记录 |
| 安装态 | 静默覆盖安装退出码 0；Desktop 与 sidecar 正常运行，4545 / 46899 监听，API 与 Remote 返回 200，正式页面引用 static v107 和 `icon.svg?v=107` |
| 小尺寸视觉 | 从安装态 exe 提取 16px 关联图标人工检查，暖白猫脸、橘耳与深色五官可辨 |
