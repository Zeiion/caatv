@echo off
setlocal

powershell -NoProfile -ExecutionPolicy Bypass -File "%~dp0start-caatv.ps1" %*
exit /b %ERRORLEVEL%
