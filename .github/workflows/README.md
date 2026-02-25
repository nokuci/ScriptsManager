# GitHub Actions 自动化打包

本目录包含 GitHub Actions 工作流配置，用于自动化构建 Windows 和 macOS 版本。

## 使用方法

### 方式 1：推送 Tag 触发（推荐）

```bash
# 创建并推送 tag
git tag v1.0.0
git push origin v1.0.0
```

GitHub Actions 会自动：
1. 在 Windows 云主机上构建 Windows 版本
2. 在 macOS 云主机上构建 macOS 版本
3. 创建 GitHub Release 并上传所有安装包

### 方式 2：手动触发

1. 访问 GitHub 仓库的 Actions 页面
2. 选择 "分权限打包发布" 工作流
3. 点击 "Run workflow" 按钮
4. 等待构建完成后，在 Actions 页面下载产物

## 产物说明

每次构建会生成 4 个文件：

| 文件名 | 说明 |
|--------|------|
| ScriptManager-全功能-windows.exe | Windows 全功能版 |
| ScriptManager-账户中心-windows.exe | Windows 账户中心版 |
| ScriptManager-全功能-macos.zip | macOS 全功能版（需解压） |
| ScriptManager-账户中心-macos.zip | macOS 账户中心版（需解压） |

## 前置条件

1. 将代码推送到 GitHub（公开或私有仓库均可）
2. 确保仓库已启用 GitHub Actions
3. 对于私有仓库，确保有足够的 Actions 分钟数

## 费用说明

- **公开仓库**：完全免费，无限制
- **私有仓库**：
  - 免费账户：每月 2000 分钟
  - macOS 构建消耗倍率：10x（即 1 分钟实际消耗 10 分钟配额）
  - 单次完整构建约需 10-15 分钟

## 故障排查

如果构建失败，请检查：

1. Go 版本是否兼容（当前配置为 1.21）
2. Node.js 版本是否兼容（当前配置为 20）
3. `frontend/package.json` 中的依赖是否正确
4. `wails.json` 配置是否正确

## 本地构建

如果不想使用 GitHub Actions，仍然可以使用本地脚本：

- Windows：`.\scripts\build-default.ps1` 或 `.\scripts\build-account-center.ps1`
- macOS：`./scripts/build-default.sh` 或 `./scripts/build-account-center.sh`
