param(
    [string]$OutExe = "mlite.exe",
    [string]$ReleaseDir = "Release"
)

$root = (Get-Location).Path
$assetsDir = Join-Path -Path $root -ChildPath "assets"

# 从 assets/unactivated.ico 生成 exe 图标资源（rsrc.syso）
$iconIco = Join-Path -Path $assetsDir -ChildPath "unactivated.ico"
$rsrcSyso = Join-Path -Path $root -ChildPath "rsrc.syso"

if (Test-Path $iconIco) {
    $goPath = (go env GOPATH).Trim()
    $rsrcExe = Join-Path -Path $goPath -ChildPath "bin\rsrc.exe"
    if (-not (Test-Path $rsrcExe)) {
        Write-Host "Installing rsrc ..."
        go install github.com/akavel/rsrc@latest
        if ($LASTEXITCODE -ne 0) {
            Write-Warning "Failed to install rsrc. exe icon resource will be skipped."
        }
    }

    if (Test-Path $rsrcExe) {
        Write-Host "Generating $rsrcSyso from $iconIco ..."
        & $rsrcExe -ico $iconIco -o $rsrcSyso
        if ($LASTEXITCODE -ne 0) {
            Write-Warning "Failed to generate $rsrcSyso. exe icon resource will be skipped."
        }
    }
} else {
    Write-Warning "$iconIco not found. exe icon resource will be skipped."
}

# 注入版本号（优先使用 git describe 标签，否则 dev）
$version = "dev"
if (git rev-parse --is-inside-work-tree 2>$null) {
    $desc = git describe --tags --always 2>$null
    if ($desc) {
        $version = $desc
    }
}
$ldflags = "-s -w -H windowsgui -X main.version=$version"

Write-Host "Building $OutExe (version=$version)..."
go build -trimpath -ldflags $ldflags -o $OutExe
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

# 清理主目录中由构建流程生成的文件
$cleanupFiles = @(
    $OutExe,
    $rsrcSyso
)

foreach ($f in $cleanupFiles) {
    if (Test-Path $f) {
        Remove-Item -Path $f -Force
    }
}