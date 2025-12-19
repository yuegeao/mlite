param(
    [string]$OutExe = "mlite.exe",
    [string]$ReleaseDir = "Release"
)

Write-Host "Building $OutExe..."
go build -trimpath -ldflags '-s -w -H windowsgui' -o $OutExe
if ($LASTEXITCODE -ne 0) {
    Write-Error "Build failed"
    exit $LASTEXITCODE
}

# 从环境变量查找 UPX，优先使用 UPX_PATH，其次 UPX，然后再查找 PATH 中的 upx.exe
$upxPath = $null
if ($env:UPX_PATH -and (Test-Path $env:UPX_PATH)) {
    $upxPath = $env:UPX_PATH
} elseif ($env:UPX -and (Test-Path $env:UPX)) {
    $upxPath = $env:UPX
} else {
    $cmd = Get-Command upx.exe -ErrorAction SilentlyContinue
    if ($cmd) {
        $upxPath = $cmd.Source
    }
}

if ($upxPath) {
    Write-Host "Compressing $OutExe with UPX at $upxPath ..."
    & $upxPath --best --lzma $OutExe
    if ($LASTEXITCODE -ne 0) {
        Write-Warning "UPX compression failed (exit code $LASTEXITCODE). Continuing without UPX."
    } else {
        Write-Host "UPX compression finished."
    }
} else {
    Write-Warning "UPX not found in environment variables or PATH. Skipping compression."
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