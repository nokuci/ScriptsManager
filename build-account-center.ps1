# 账户中心包：仅包含 FB消耗计算 等账户中心功能
# 务必用本脚本或 "wails build" 打包，不要用 "go build"，否则 exe 运行会报 build tags 错误。
# 在项目根目录执行: .\build-account-center.ps1

$ErrorActionPreference = "Stop"
$ProjectRoot = $PSScriptRoot
Set-Location $ProjectRoot

$env:VITE_APP_PROFILE = "account_center"
wails build
if ($LASTEXITCODE -ne 0) { exit $LASTEXITCODE }

$exePath = Join-Path $ProjectRoot "build\bin\interlace-webhook-check.exe"
if (Test-Path $exePath) {
    Write-Host "`n打包成功。可执行文件: $exePath" -ForegroundColor Green
    Write-Host "请运行上述路径的 exe，不要运行用 go build 生成的 exe。"
} else {
    Write-Host "`n请检查 build 目录下的输出文件位置。" -ForegroundColor Yellow
}
