@echo off
setlocal

set "APP_DIR=%~dp0"
set "APP_EXE=%APP_DIR%caatv.exe"
if not defined CAATV_ADDR set "CAATV_ADDR=:4545"
if not defined CAATV_DATA_DIR set "CAATV_DATA_DIR=%APP_DIR%.caatv"

echo [caatv] starting packaged app on %CAATV_ADDR%

if not exist "%APP_EXE%" (
  echo [caatv] missing executable: %APP_EXE%
  exit /b 1
)

if defined CAATV_NAME (
  start "CAATV" "%APP_EXE%" --addr "%CAATV_ADDR%" --data-dir "%CAATV_DATA_DIR%" --name "%CAATV_NAME%"
) else (
  start "CAATV" "%APP_EXE%" --addr "%CAATV_ADDR%" --data-dir "%CAATV_DATA_DIR%"
)

exit /b 0
