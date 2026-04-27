@echo off
setlocal

cd /d "%~dp0..\desktop\tauri-shell"
npm install || exit /b 1
npm run tauri:build:windows
