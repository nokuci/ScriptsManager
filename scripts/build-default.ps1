# 全功能包：包含所有功能入口（核对API-DB、文件转换、汇率计算、交易统计、数据分析、异常交易、FB消耗计算）
# 在项目根目录执行: .\scripts\build-default.ps1
# Windows 上只打包 Windows 版本（macOS 交叉编译不支持，需在 Mac 上执行 .sh 脚本）

$ErrorActionPreference = "Stop"
$ProjectRoot = (Get-Item $PSScriptRoot).Parent.FullName
Set-Location $ProjectRoot

$binDir = Join-Path $ProjectRoot "build\bin"
$env:VITE_APP_PROFILE = "default"

Write-Host "========================================" -ForegroundColor Cyan
Write-Host "正在打包全功能版 - Windows (amd64)" -ForegroundColor Cyan
Write-Host "========================================`n" -ForegroundColor Cyan

try {
    wails build -platform windows/amd64
    if ($LASTEXITCODE -ne 0) { throw "wails build 失败" }
} catch {
    Write-Host "`n[错误] Windows 打包失败: $_" -ForegroundColor Red
    exit 1
}

$exePath = Join-Path $binDir "ScriptManager.exe"
if (Test-Path $exePath) {
    $exeDest = Join-Path $binDir "ScriptManager-全功能-windows.exe"
    Copy-Item -Path $exePath -Destination $exeDest -Force
    Remove-Item -Path $exePath -Force
    Write-Host "`n========================================" -ForegroundColor Green
    Write-Host "[成功] Windows 版本已生成" -ForegroundColor Green
    Write-Host "========================================" -ForegroundColor Green
    Write-Host "文件位置: $exeDest" -ForegroundColor White
}

Write-Host "`n[提示] macOS 版本需要在 macOS 系统上执行: ./scripts/build-default.sh" -ForegroundColor Yellow
Write-Host "       原因: Wails 不支持从 Windows 交叉编译到 macOS`n" -ForegroundColor Yellow
