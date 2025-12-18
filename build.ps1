param(
    [string]$OutExe = "mlite.exe",
    [string]$ReleaseDir = "Release"
)

Write-Host "Building $OutExe..."
go build -ldflags "-H windowsgui" -o $OutExe
if ($LASTEXITCODE -ne 0) {
    Write-Error "Build failed"
    exit $LASTEXITCODE
}

$root = (Get-Location).Path
$releasePath = Join-Path -Path $root -ChildPath $ReleaseDir

if (Test-Path $releasePath) {
    Remove-Item -LiteralPath $releasePath -Recurse -Force
}
New-Item -ItemType Directory -Path $releasePath | Out-Null

# 要复制的文件（存在则复制）
$files = @(
    $OutExe,
    "config.json",
    "README.md",
    "LICENSE"
)

foreach ($f in $files) {
    if (Test-Path $f) {
        Copy-Item -Path $f -Destination $releasePath -Force
    }
}

# 要复制的目录（存在则复制）
$folders = @(
    "assets"
)

foreach ($d in $folders) {
    if (Test-Path $d) {
        Copy-Item -Path $d -Destination $releasePath -Recurse -Force
    }
}

Write-Host "Release prepared: $releasePath"