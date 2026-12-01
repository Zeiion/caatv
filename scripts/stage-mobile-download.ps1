param(
  [string]$ApkPath = "",
  [string]$SourceRevision = ""
)

$ErrorActionPreference = "Stop"
$repoRoot = Split-Path -Parent $PSScriptRoot
if (-not $ApkPath) {
  $ApkPath = Join-Path $repoRoot "mobile\android\app\build\outputs\apk\debug\app-debug.apk"
}
$resolvedApk = (Resolve-Path -LiteralPath $ApkPath).Path
$downloadDir = Join-Path $repoRoot "ui\static\downloads"
$downloadPath = Join-Path $downloadDir "CAATV-Mobile-0.2.3-debug.apk"
New-Item -ItemType Directory -Path $downloadDir -Force | Out-Null
$sourceArchive = Join-Path $repoRoot "ui/static/assets/CAATV-Mobile-0.2.3-source.zip"
$tempArchive = Join-Path ([IO.Path]::GetTempPath()) ([guid]::NewGuid().ToString() + ".zip")
try {
  $sourcePaths = @("mobile/android", "mobile/ios", "mobile/README.md", "scripts/test-mobile-reconnect.swift",
    "LICENSE", "licenses/android", "licenses/CAATV-MIT-legacy.txt")
  if ($SourceRevision) {
    git -C $repoRoot archive --format=zip --prefix=CAATV/ -o $tempArchive $SourceRevision -- $sourcePaths
    if ($LASTEXITCODE -ne 0) { throw "Could not archive mobile sources at $SourceRevision" }
  } else {
    # Read file contents from disk so the archive matches a build with uncommitted changes.
    $paths = git -C $repoRoot -c core.quotepath=false ls-files --cached --others --exclude-standard -- $sourcePaths
    if ($LASTEXITCODE -ne 0) { throw "Could not list mobile sources" }
    Add-Type -AssemblyName System.IO.Compression
    Add-Type -AssemblyName System.IO.Compression.FileSystem
    $zip = [IO.Compression.ZipFile]::Open($tempArchive, [IO.Compression.ZipArchiveMode]::Create)
    try {
      foreach ($path in $paths) {
        $file = Join-Path $repoRoot $path
        if (Test-Path -LiteralPath $file -PathType Leaf) {
          [IO.Compression.ZipFileExtensions]::CreateEntryFromFile($zip, $file, "CAATV/$path") | Out-Null
        }
      }
    } finally {
      $zip.Dispose()
    }
  }
  Copy-Item -LiteralPath $tempArchive -Destination $sourceArchive -Force
} finally {
  if (Test-Path -LiteralPath $tempArchive) { Remove-Item -LiteralPath $tempArchive }
}
Copy-Item -LiteralPath $resolvedApk -Destination $downloadPath -Force
$hash = Get-FileHash -Algorithm SHA256 -LiteralPath $downloadPath
$file = Get-Item -LiteralPath $downloadPath
Write-Host "staged $($file.FullName)"
Write-Host "bytes=$($file.Length)"
Write-Host "sha256=$($hash.Hash)"
