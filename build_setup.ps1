# 构建 RH2API-Setup.exe（单文件安装包）
# 用法：.\build_setup.ps1            完整构建（含前端）
#       .\build_setup.ps1 -SkipWeb   跳过前端构建

param([switch]$SkipWeb)

$ErrorActionPreference = 'Stop'
$root = Split-Path -Parent $MyInvocation.MyCommand.Path
Set-Location $root

Write-Host '[1/4] 构建前端' -ForegroundColor Cyan
if (-not $SkipWeb) {
    Push-Location web
    npm run build
    if ($LASTEXITCODE -ne 0) { throw '前端构建失败' }
    Pop-Location
}

Write-Host '[2/4] 构建主程序' -ForegroundColor Cyan
go build -ldflags '-s -w' -o bin\rh2api.exe .\cmd\runninghub2api
if ($LASTEXITCODE -ne 0) { throw '主程序构建失败' }

Write-Host '[3/4] 填充安装包 payload' -ForegroundColor Cyan
$payload = Join-Path $root 'cmd\setup\payload'
if (Test-Path $payload) { Remove-Item $payload -Recurse -Force }
New-Item -ItemType Directory -Path $payload -Force | Out-Null
Copy-Item 'bin\rh2api.exe' (Join-Path $payload 'rh2api.exe')
$webDest = Join-Path $payload 'web\dist'
New-Item -ItemType Directory -Path $webDest -Force | Out-Null
Copy-Item 'web\dist\*' $webDest -Recurse

Write-Host '[4/4] 构建安装包' -ForegroundColor Cyan
New-Item -ItemType Directory -Path 'dist' -Force | Out-Null
go build -ldflags '-s -w' -o 'dist\RH2API-Setup.exe' .\cmd\setup
if ($LASTEXITCODE -ne 0) { throw '安装包构建失败' }

$file = Get-Item 'dist\RH2API-Setup.exe'
Write-Host ''
Write-Host ("完成：" + $file.FullName) -ForegroundColor Green
Write-Host ("体积：" + [math]::Round($file.Length / 1MB, 1) + " MB")