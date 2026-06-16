@echo off
REM CAATV one-click package + launch (double-click to run).
REM Skips the build when the source fingerprint is unchanged, then starts the exe.
REM Examples: caatv-pack-run.bat -Force / caatv-pack-run.bat -NoOpen
setlocal
powershell -NoProfile -ExecutionPolicy Bypass -File "%~dp0scripts\caatv-pack-run.ps1" %*
set EXITCODE=%ERRORLEVEL%
if not "%EXITCODE%"=="0" (
  echo.
  echo [caatv] failed with exit code %EXITCODE%
  pause
)
endlocal & exit /b %EXITCODE%
