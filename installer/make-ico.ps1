# 把原始 logo（白底圆角方块）转成安装包 / exe / 托盘用的 .ico
#
# 用法：.\installer\make-ico.ps1 -Source "C:\path\to\logo.png"
# 产出：installer\icon.ico（正常）、installer\icon-off.ico（灰度，用于服务停止）
#
# 处理要点：
#   1. 裁掉原图四周的投影/背景，只保留白色圆角块
#   2. 按圆角做透明遮罩，深色任务栏上不会出现白框
#   3. 256 用 PNG 压缩，其余尺寸用 32bpp BMP（兼容老接口）

param(
    [Parameter(Mandatory = $true)][string]$Source,
    [double]$Inset = 0.054,   # 四周要裁掉的比例（原图的白块边界）
    [double]$Radius = 0.20    # 圆角半径占裁切后边长的比例
)

$ErrorActionPreference = 'Stop'
Add-Type -AssemblyName System.Drawing

$sizes = @(16, 24, 32, 48, 64, 128, 256)

function New-RoundedBitmap([System.Drawing.Image]$src, [int]$size, [double]$radiusRatio, [double]$dim) {
    $bmp = New-Object System.Drawing.Bitmap($size, $size, [System.Drawing.Imaging.PixelFormat]::Format32bppArgb)
    $g = [System.Drawing.Graphics]::FromImage($bmp)
    $g.SmoothingMode = [System.Drawing.Drawing2D.SmoothingMode]::AntiAlias
    $g.InterpolationMode = [System.Drawing.Drawing2D.InterpolationMode]::HighQualityBicubic
    $g.PixelOffsetMode = [System.Drawing.Drawing2D.PixelOffsetMode]::HighQuality
    $g.Clear([System.Drawing.Color]::Transparent)

    $r = [float]($size * $radiusRatio)
    $path = New-Object System.Drawing.Drawing2D.GraphicsPath
    $d = $r * 2
    $path.AddArc(0, 0, $d, $d, 180, 90)
    $path.AddArc($size - $d, 0, $d, $d, 270, 90)
    $path.AddArc($size - $d, $size - $d, $d, $d, 0, 90)
    $path.AddArc(0, $size - $d, $d, $d, 90, 90)
    $path.CloseFigure()

    $g.SetClip($path)
    $g.DrawImage($src, (New-Object System.Drawing.Rectangle(0, 0, $size, $size)))

    if ($dim -lt 1.0) {
        # 灰度 + 降低不透明度：表示服务已停止
        $attr = New-Object System.Drawing.Imaging.ImageAttributes
        $matrix = New-Object System.Drawing.Imaging.ColorMatrix
        $matrix.Matrix00 = 0.30
        $matrix.Matrix01 = 0.30
        $matrix.Matrix02 = 0.30
        $matrix.Matrix10 = 0.59
        $matrix.Matrix11 = 0.59
        $matrix.Matrix12 = 0.59
        $matrix.Matrix20 = 0.11
        $matrix.Matrix21 = 0.11
        $matrix.Matrix22 = 0.11
        $matrix.Matrix33 = [float]$dim
        $matrix.Matrix41 = 0.0
        $attr.SetColorMatrix($matrix)
        $rect = New-Object System.Drawing.Rectangle(0, 0, $size, $size)
        $overlay = New-Object System.Drawing.Bitmap($size, $size, [System.Drawing.Imaging.PixelFormat]::Format32bppArgb)
        $g2 = [System.Drawing.Graphics]::FromImage($overlay)
        $g2.DrawImage($bmp, $rect, 0, 0, $size, $size, [System.Drawing.GraphicsUnit]::Pixel, $attr)
        $g2.Dispose()
        $g.Dispose()
        $bmp.Dispose()
        return $overlay
    }

    $g.Dispose()
    return $bmp
}

function Get-DibBytes([System.Drawing.Bitmap]$bmp) {
    $size = $bmp.Width
    $ms = New-Object System.IO.MemoryStream
    $bw = New-Object System.IO.BinaryWriter($ms)
    $bw.Write([uint32]40)
    $bw.Write([int32]$size)
    $bw.Write([int32]($size * 2))
    $bw.Write([uint16]1)
    $bw.Write([uint16]32)
    $bw.Write([uint32]0)
    $bw.Write([uint32]($size * $size * 4 + ((([math]::Ceiling($size / 32.0) * 4)) * $size)))
    $bw.Write([int32]0); $bw.Write([int32]0)
    $bw.Write([uint32]0); $bw.Write([uint32]0)

    for ($y = $size - 1; $y -ge 0; $y--) {
        for ($x = 0; $x -lt $size; $x++) {
            $c = $bmp.GetPixel($x, $y)
            $bw.Write([byte]$c.B); $bw.Write([byte]$c.G); $bw.Write([byte]$c.R); $bw.Write([byte]$c.A)
        }
    }
    $maskRow = [int]([math]::Ceiling($size / 32.0) * 4)
    $mask = New-Object 'byte[]' ($maskRow * $size)
    $bw.Write($mask)
    $bw.Flush()
    return $ms.ToArray()
}

function Get-PngBytes([System.Drawing.Bitmap]$bmp) {
    $ms = New-Object System.IO.MemoryStream
    $bmp.Save($ms, [System.Drawing.Imaging.ImageFormat]::Png)
    return $ms.ToArray()
}

function Write-Ico([string]$Path, [System.Collections.ArrayList]$Images) {
    $fs = [System.IO.File]::Create($Path)
    $bw = New-Object System.IO.BinaryWriter($fs)
    $bw.Write([uint16]0); $bw.Write([uint16]1); $bw.Write([uint16]$Images.Count)
    $offset = 6 + 16 * $Images.Count
    foreach ($img in $Images) {
        $w = if ($img.Size -ge 256) { 0 } else { $img.Size }
        $bw.Write([byte]$w); $bw.Write([byte]$w)
        $bw.Write([byte]0); $bw.Write([byte]0)
        $bw.Write([uint16]1); $bw.Write([uint16]32)
        $bw.Write([uint32]$img.Data.Length)
        $bw.Write([uint32]$offset)
        $offset += $img.Data.Length
    }
    foreach ($img in $Images) { $bw.Write([byte[]]$img.Data) }
    $bw.Flush(); $fs.Close()
}

$img = [System.Drawing.Image]::FromFile($Source)
try {
    $side = $img.Width
    $crop = [int]($side * $Inset)
    $cropSize = $side - 2 * $crop
    $cropped = New-Object System.Drawing.Bitmap($cropSize, $cropSize)
    $cg = [System.Drawing.Graphics]::FromImage($cropped)
    $cg.DrawImage($img, (New-Object System.Drawing.Rectangle(0, 0, $cropSize, $cropSize)),
        (New-Object System.Drawing.Rectangle($crop, $crop, $cropSize, $cropSize)),
        [System.Drawing.GraphicsUnit]::Pixel)
    $cg.Dispose()
}
finally { $img.Dispose() }

foreach ($variant in @(@{ Name = 'icon.ico'; Dim = 1.0 }, @{ Name = 'icon-off.ico'; Dim = 0.45 })) {
    $images = New-Object System.Collections.ArrayList
    foreach ($s in $sizes) {
        $bmp = New-RoundedBitmap $cropped $s $Radius $variant.Dim
        $data = if ($s -ge 256) { Get-PngBytes $bmp } else { Get-DibBytes $bmp }
        [void]$images.Add(@{ Size = $s; Data = $data })
        $bmp.Dispose()
    }
    $out = Join-Path $PSScriptRoot $variant.Name
    Write-Ico $out $images
    Write-Output ("$($variant.Name)  " + [math]::Round((Get-Item $out).Length / 1KB, 1) + " KB")
}
$cropped.Dispose()