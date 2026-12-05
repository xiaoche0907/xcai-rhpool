# 构建 Inno Setup 安装包
# 用法：.\build_setup.ps1            完整构建（含前端）
#       .\build_setup.ps1 -SkipWeb   跳过前端构建

param([switch]$SkipWeb)

$ErrorActionPreference = 'Stop'
$root = Split-Path -Parent $MyInvocation.MyCommand.Path
Set-Location $root

$ver = (Select-String -Path 'installer\installer.iss' -Pattern '#define AppVersion "(.+?)"').Matches[0].Groups[1].Value
Write-Host "构建版本：$ver" -ForegroundColor Yellow

Write-Host '[1/5] 构建前端' -ForegroundColor Cyan
if (-not $SkipWeb) {
    Push-Location web
    npm run build
    $code = $LASTEXITCODE
    Pop-Location
    if ($code -ne 0) { throw '前端构建失败' }
}

Write-Host '[2/5] 构建主程序' -ForegroundColor Cyan
go build -ldflags '-s -w' -o bin\rh2api.exe .\cmd\runninghub2api
if ($LASTEXITCODE -ne 0) { throw '主程序构建失败' }

Write-Host '[3/5] 构建托盘管理器' -ForegroundColor Cyan
go build -ldflags '-H windowsgui -s -w' -o bin\RH2API-Tray.exe .\cmd\tray
if ($LASTEXITCODE -ne 0) { throw '托盘管理器构建失败' }

Write-Host '[4/5] 准备安装文件' -ForegroundColor Cyan
$buildDir = Join-Path $root 'build'
if (Test-Path $buildDir) { Remove-Item $buildDir -Recurse -Force }
$stage = Join-Path $buildDir 'stage'
New-Item -ItemType Directory -Path $stage -Force | Out-Null
Copy-Item 'bin\rh2api.exe' $stage
Copy-Item 'bin\RH2API-Tray.exe' $stage
Copy-Item 'installer\UserGuide-CN.txt' $stage
New-Item -ItemType Directory -Path (Join-Path $stage 'web\dist') -Force | Out-Null
Copy-Item 'web\dist\*' (Join-Path $stage 'web\dist') -Recurse

Write-Host '[5/5] 编译安装包' -ForegroundColor Cyan
$iscc = Join-Path $root 'tools\InnoSetup\ISCC.exe'
if (-not (Test-Path $iscc)) { throw "找不到 ISCC.exe：$iscc（需要 Inno Setup 6）" }
& $iscc (Join-Path $root 'installer\installer.iss')
if ($LASTEXITCODE -ne 0) { throw '安装包编译失败' }

$file = Get-Item (Join-Path $root "dist\RH2API-Setup-v$ver.exe")
Write-Host ''
Write-Host ("完成：" + $file.FullName) -ForegroundColor Green
Write-Host ("体积：" + [math]::Round($file.Length / 1MB, 2) + " MB")