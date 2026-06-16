# CAATV 一键打包并启动（Windows）
#
# 流程：
#   1. 计算当前源码指纹（Go 源码 + UI 资源 + 构建配置的 SHA256）。
#   2. 与上次打包记录的指纹比较；若一致且 exe 已存在，则跳过打包。
#   3. 指纹变化（或带 -Force / exe 缺失）时调用 caatv.ps1 build 重新打包，并写入新指纹。
#   4. 通过 caatv.ps1 package-start 启动发布版 exe（默认自动打开控制台页面）。
#
# 用法：
#   .\scripts\caatv-pack-run.ps1            # 智能打包并启动
#   .\scripts\caatv-pack-run.ps1 -Force     # 忽略指纹，强制重新打包
#   .\scripts\caatv-pack-run.ps1 -NoOpen    # 不自动打开浏览器
#   .\scripts\caatv-pack-run.ps1 -Foreground

[CmdletBinding()]
param(
  [string]$Addr = $(if ($env:CAATV_ADDR) { $env:CAATV_ADDR } else { ":4545" }),
  [string]$Name = $(if ($env:CAATV_NAME) { $env:CAATV_NAME } else { "" }),
  [string]$DistDir = $(if ($env:CAATV_DIST_DIR) { $env:CAATV_DIST_DIR } else { "" }),
  [switch]$Force,
  [switch]$NoOpen,
  [switch]$Foreground
)

$ErrorActionPreference = "Stop"

$ScriptDir = $PSScriptRoot
$RepoRoot = Split-Path -Parent $ScriptDir
$Caatv = Join-Path $ScriptDir "caatv.ps1"

if (-not (Test-Path -LiteralPath (Join-Path $RepoRoot "go.mod"))) {
  throw "未找到 go.mod，请在 CAATV 源码仓库中运行该脚本"
}
if (-not (Test-Path -LiteralPath $Caatv)) {
  throw "未找到 caatv.ps1：$Caatv"
}

function Write-Step {
  param([string]$Message)
  Write-Host "[caatv] $Message"
}

function Resolve-ReleaseDir {
  if ($DistDir) {
    if ([System.IO.Path]::IsPathRooted($DistDir)) {
      return $DistDir
    }
    return (Join-Path $RepoRoot $DistDir)
  }
  return (Join-Path $RepoRoot "dist\caatv-windows-amd64")
}

# 收集影响构建产物的源码文件：Go 源码（排除测试）、嵌入的 UI 资源、构建配置。
function Get-SourceFiles {
  param([string]$Root)
  $files = New-Object System.Collections.Generic.List[string]
  foreach ($dir in @("cmd", "internal", "ui")) {
    $full = Join-Path $Root $dir
    if (Test-Path -LiteralPath $full) {
      Get-ChildItem -LiteralPath $full -Recurse -File -ErrorAction SilentlyContinue |
        Where-Object { $_.Extension -eq ".go" -and $_.Name -notlike "*_test.go" } |
        ForEach-Object { $files.Add($_.FullName) }
    }
  }
  $assetRoot = Join-Path $Root "ui\static"
  if (Test-Path -LiteralPath $assetRoot) {
    Get-ChildItem -LiteralPath $assetRoot -Recurse -File -ErrorAction SilentlyContinue |
      ForEach-Object { $files.Add($_.FullName) }
  }
  foreach ($name in @("go.mod", "go.sum", "tailwind.config.js", "package.json")) {
    $p = Join-Path $Root $name
    if (Test-Path -LiteralPath $p) { $files.Add($p) }
  }
  return $files
}

# 把所有源码文件的内容与相对路径汇总成一个稳定的 SHA256 指纹。
function Get-SourceHash {
  param([string]$Root)
  $sha = [System.Security.Cryptography.SHA256]::Create()
  try {
    $builder = New-Object System.Text.StringBuilder
    $files = Get-SourceFiles -Root $Root | Sort-Object
    foreach ($file in $files) {
      $relative = $file.Substring($Root.Length).TrimStart('\', '/')
      $bytes = [System.IO.File]::ReadAllBytes($file)
      $digest = [System.BitConverter]::ToString($sha.ComputeHash($bytes)).Replace('-', '')
      [void]$builder.Append($relative).Append('|').Append($digest).Append("`n")
    }
    $final = $sha.ComputeHash([System.Text.Encoding]::UTF8.GetBytes($builder.ToString()))
    return ([System.BitConverter]::ToString($final).Replace('-', '')).ToLower()
  } finally {
    $sha.Dispose()
  }
}

$ReleaseDir = Resolve-ReleaseDir
$ExePath = Join-Path $ReleaseDir "caatv.exe"
$HashPath = Join-Path $ReleaseDir ".source-hash"

Write-Step "计算源码指纹…"
$currentHash = Get-SourceHash -Root $RepoRoot
$storedHash = ""
if (Test-Path -LiteralPath $HashPath) {
  $storedHash = (Get-Content -LiteralPath $HashPath -Raw).Trim()
}
$exeExists = Test-Path -LiteralPath $ExePath

if (-not $Force -and $exeExists -and $storedHash -eq $currentHash) {
  Write-Step "源码未变更（hash $($currentHash.Substring(0, 12))…），跳过打包"
} else {
  if ($Force) {
    Write-Step "已指定 -Force，强制重新打包…"
  } elseif (-not $exeExists) {
    Write-Step "未找到发布版 exe，开始打包…"
  } else {
    Write-Step "源码已变更，开始打包…"
  }

  $buildArgs = @("build")
  if ($DistDir) { $buildArgs += @("-DistDir", $DistDir) }
  & $Caatv @buildArgs
  if ($LASTEXITCODE -ne 0) {
    throw "打包失败（caatv.ps1 build 退出码 $LASTEXITCODE）"
  }
  # Build-Release 会重建发布目录，因此指纹必须在打包之后写入。
  if (-not (Test-Path -LiteralPath $ReleaseDir)) {
    New-Item -ItemType Directory -Path $ReleaseDir -Force | Out-Null
  }
  Set-Content -LiteralPath $HashPath -Value $currentHash -NoNewline
  Write-Step "打包完成，已记录指纹"
}

Write-Step "启动 CAATV…"
$startArgs = @("package-start")
if (-not $NoOpen) { $startArgs += "-Open" }
if ($Foreground) { $startArgs += "-Foreground" }
if ($Addr) { $startArgs += @("-Addr", $Addr) }
if ($Name) { $startArgs += @("-Name", $Name) }
if ($DistDir) { $startArgs += @("-DistDir", $DistDir) }
& $Caatv @startArgs
exit $LASTEXITCODE
