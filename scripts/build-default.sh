#!/usr/bin/env bash
# 全功能包：包含所有功能入口
# 在项目根目录执行: ./scripts/build-default.sh
# 打包 Windows (amd64) 与 macOS (universal)，产物统一放在 build/bin/，命名为 ScriptManager-全功能-windows.exe / ScriptManager-全功能-macos.app

set -e
cd "$(dirname "$0")/.."
export VITE_APP_PROFILE=default
wails build -platform windows/amd64,darwin/universal

BIN_DIR="build/bin"
echo ""

if [ -f "$BIN_DIR/ScriptManager.exe" ]; then
  mv "$BIN_DIR/ScriptManager.exe" "$BIN_DIR/ScriptManager-全功能-windows.exe"
  echo "[Windows] 打包成功: $BIN_DIR/ScriptManager-全功能-windows.exe"
fi
if [ -d "$BIN_DIR/ScriptManager.app" ]; then
  mv "$BIN_DIR/ScriptManager.app" "$BIN_DIR/ScriptManager-全功能-macos.app"
  echo "[macOS] 打包成功: $BIN_DIR/ScriptManager-全功能-macos.app"
fi
echo "所有打包文件位于 build/bin/，请勿使用 go build 生成的二进制。"
