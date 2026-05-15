@echo off
setlocal

cd /d "%~dp0..\desktop\tauri-shell"

if "%CAATV_NPM_INSTALL%"=="1" (
  npm ci --no-audit --no-fund || exit /b 1
) else if not exist node_modules (
  npm ci --no-audit --no-fund || exit /b 1
)

npm run tauri:build:windows
