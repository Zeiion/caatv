@echo off
setlocal

set "ROOT_DIR=%~dp0.."
pushd "%ROOT_DIR%"

if not defined CAATV_DIST_DIR set "CAATV_DIST_DIR=dist\caatv-windows-amd64"

if exist "%CAATV_DIST_DIR%" rmdir /s /q "%CAATV_DIST_DIR%"
mkdir "%CAATV_DIST_DIR%"

echo [caatv] building windows package in %CAATV_DIST_DIR%
set "GOOS=windows"
set "GOARCH=amd64"
set "CGO_ENABLED=0"
go build -trimpath -o "%CAATV_DIST_DIR%\caatv.exe" .\cmd\caatv-server
if errorlevel 1 (
  popd
  exit /b 1
)

copy /Y README.md "%CAATV_DIST_DIR%\README.md" >nul
copy /Y scripts\start-caatv.bat "%CAATV_DIST_DIR%\start-caatv.bat" >nul
copy /Y scripts\start-caatv.ps1 "%CAATV_DIST_DIR%\start-caatv.ps1" >nul

if exist "%CAATV_DIST_DIR%.zip" del /f /q "%CAATV_DIST_DIR%.zip"
powershell -NoProfile -NonInteractive -Command "Compress-Archive -Path '%CAATV_DIST_DIR%\*' -DestinationPath '%CAATV_DIST_DIR%.zip' -Force"

echo [caatv] package ready:
echo   %CAATV_DIST_DIR%\caatv.exe
echo   %CAATV_DIST_DIR%.zip

popd
exit /b 0

