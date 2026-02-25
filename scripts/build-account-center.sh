#!/usr/bin/env bash
# 账户中心包：仅包含 FB消耗计算 等账户中心功能
# 在项目根目录执行: ./scripts/build-account-center.sh
# 打包 Windows (amd64) 与 macOS (universal)，产物统一放在 build/bin/，命名为 ScriptManager-账户中心-windows.exe / ScriptManager-账户中心-macos.app

set -e
cd "$(dirname "$0")/.."
export VITE_APP_PROFILE=account_center
wails build -platform windows/amd64,darwin/universal

BIN_DIR="build/bin"
echo ""

if [ -f "$BIN_DIR/ScriptManager.exe" ]; then
  mv "$BIN_DIR/ScriptManager.exe" "$BIN_DIR/ScriptManager-账户中心-windows.exe"
  echo "[Windows] 打包成功: $BIN_DIR/ScriptManager-账户中心-windows.exe"
fi
if [ -d "$BIN_DIR/ScriptManager.app" ]; then
  mv "$BIN_DIR/ScriptManager.app" "$BIN_DIR/ScriptManager-账户中心-macos.app"
  echo "[macOS] 打包成功: $BIN_DIR/ScriptManager-账户中心-macos.app"
fi
echo "所有打包文件位于 build/bin/，请勿使用 go build 生成的二进制。"
