@echo off
REM CAATV 一键打包并启动（双击运行）。
REM 智能跳过未变更的打包，然后启动发布版 exe。
REM 传参示例： caatv-pack-run.bat -Force / -NoOpen
setlocal
powershell -NoProfile -ExecutionPolicy Bypass -File "%~dp0scripts\caatv-pack-run.ps1" %*
set EXITCODE=%ERRORLEVEL%
if not "%EXITCODE%"=="0" (
  echo.
  echo [caatv] 运行失败，退出码 %EXITCODE%
  pause
)
endlocal & exit /b %EXITCODE%
