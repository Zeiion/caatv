@echo off
setlocal

set "ROOT_DIR=%~dp0.."
pushd "%ROOT_DIR%"

if not defined CAATV_ADDR set "CAATV_ADDR=:4545"
if not defined CAATV_DATA_DIR set "CAATV_DATA_DIR=.caatv"

echo [caatv] starting on %CAATV_ADDR%

if defined CAATV_NAME (
  go run .\cmd\caatv-server --addr "%CAATV_ADDR%" --data-dir "%CAATV_DATA_DIR%" --name "%CAATV_NAME%"
) else (
  go run .\cmd\caatv-server --addr "%CAATV_ADDR%" --data-dir "%CAATV_DATA_DIR%"
)

set "EXIT_CODE=%ERRORLEVEL%"
popd
exit /b %EXIT_CODE%

