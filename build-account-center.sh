#!/usr/bin/env bash
# 账户中心包：仅包含 FB消耗计算 等账户中心功能
# 在项目根目录执行: ./build-account-center.sh
export VITE_APP_PROFILE=account_center
wails build
