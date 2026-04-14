@echo off
setlocal

set "APP_DIR=%~dp0"
if not defined CAATV_ADDR set "CAATV_ADDR=:4545"
if not defined CAATV_DATA_DIR set "CAATV_DATA_DIR=%APP_DIR%.caatv"

echo [caatv] starting packaged app on %CAATV_ADDR%

if defined CAATV_NAME (
  "%APP_DIR%caatv.exe" --addr "%CAATV_ADDR%" --data-dir "%CAATV_DATA_DIR%" --name "%CAATV_NAME%"
) else (
  "%APP_DIR%caatv.exe" --addr "%CAATV_ADDR%" --data-dir "%CAATV_DATA_DIR%"
)

exit /b %ERRORLEVEL%

