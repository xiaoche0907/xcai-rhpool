# 卸载前停止本安装目录下的进程
#
# 由 installer.iss 的 [UninstallRun] 调用。
# 不能直接用 taskkill /IM：那会把同一台机器上装在别的目录的实例一起杀掉。

param([Parameter(Mandatory = $true)][string]$AppDir)

$root = (Resolve-Path -LiteralPath $AppDir -ErrorAction SilentlyContinue).Path
if (-not $root) { exit 0 }
$prefix = $root.TrimEnd('\') + '\'

Get-Process rh2api, RH2API-Starter -ErrorAction SilentlyContinue |
    Where-Object { $_.Path -and $_.Path.StartsWith($prefix, [System.StringComparison]::OrdinalIgnoreCase) } |
    ForEach-Object {
        Write-Output ("停止 " + $_.ProcessName + " (" + $_.Id + ")")
        Stop-Process -Id $_.Id -Force -ErrorAction SilentlyContinue
    }