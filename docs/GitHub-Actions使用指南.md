# GitHub Actions 自动化打包使用指南

本指南帮助你在 **Windows 上获得 macOS 版本**，无需拥有 Mac 电脑。

## 前置准备

### 1. 创建 GitHub 账号

如果还没有 GitHub 账号，访问 https://github.com 注册（免费）。

### 2. 创建 GitHub 仓库

两种方式：

#### 方式 A：从 Gitee 导入（推荐）

1. 访问 https://github.com/new/import
2. 填入你的 Gitee 仓库地址：`https://gitee.com/kuciii33/script-manager`
3. 设置仓库名称（如 `script-manager`）
4. 选择 Public（公开，免费无限制）或 Private（私有）
5. 点击 "Begin import"

#### 方式 B：手动推送

```bash
# 添加 GitHub 远程仓库
git remote add github https://github.com/你的用户名/script-manager.git

# 推送代码
git push github main
```

## 使用方法

### 方法 1：推送 Tag 自动触发（推荐）

每次需要发布新版本时：

```bash
# 1. 确保代码已提交
git add .
git commit -m "准备发布 v1.0.0"

# 2. 创建 tag
git tag v1.0.0

# 3. 推送到 GitHub（会自动触发构建）
git push github main --tags
```

**等待 10-15 分钟**，GitHub Actions 会自动：
- ✅ 在 Windows 云主机上构建 Windows 版本
- ✅ 在 macOS 云主机上构建 macOS 版本  
- ✅ 创建 Release 并上传所有安装包

### 方法 2：手动触发

1. 访问你的 GitHub 仓库
2. 点击顶部 "Actions" 标签
3. 左侧选择 "分权限打包发布"
4. 右侧点击 "Run workflow" 下拉菜单
5. 点击绿色的 "Run workflow" 按钮
6. 等待构建完成（约 10-15 分钟）
7. 点击完成的工作流，在 "Artifacts" 部分下载产物

## 查看和下载产物

### 如果是 Tag 触发（有 Release）

1. 访问仓库的 "Releases" 页面
2. 找到对应的版本（如 v1.0.0）
3. 在 "Assets" 部分下载文件：
   - `ScriptManager-全功能-windows.exe`
   - `ScriptManager-账户中心-windows.exe`
   - `ScriptManager-全功能-macos.zip`（macOS 用户需解压）
   - `ScriptManager-账户中心-macos.zip`（macOS 用户需解压）

### 如果是手动触发（无 Release）

1. 在 Actions 页面点击完成的工作流
2. 滚动到底部的 "Artifacts" 部分
3. 下载对应的 zip 文件：
   - `windows-default`（全功能 Windows 版）
   - `windows-account_center`（账户中心 Windows 版）
   - `macos-default`（全功能 macOS 版）
   - `macos-account_center`（账户中心 macOS 版）

## 费用说明

### 公开仓库（推荐）
- ✅ **完全免费**
- ✅ 无限构建次数
- ✅ 无限构建时间

### 私有仓库
- 免费账户：每月 2000 分钟
- macOS 构建消耗倍率：10x
- 单次完整构建约消耗：100-150 分钟配额（实际运行 10-15 分钟）
- 建议：如果不介意代码公开，使用公开仓库

## 同时维护 Gitee 和 GitHub

如果你想同时保留 Gitee 和 GitHub 仓库：

```bash
# 查看当前远程仓库
git remote -v

# 添加 GitHub 作为第二个远程仓库
git remote add github https://github.com/你的用户名/script-manager.git

# 推送到两个仓库
git push origin main    # 推送到 Gitee
git push github main    # 推送到 GitHub

# 推送 tag 到两个仓库
git push origin --tags
git push github --tags
```

或者使用一个命令推送到所有远程仓库：

```bash
# 配置 push 到多个远程
git remote set-url --add --push origin https://gitee.com/kuciii33/script-manager
git remote set-url --add --push origin https://github.com/你的用户名/script-manager.git

# 之后只需一个命令
git push origin main --tags
```

## 故障排查

### 构建失败

1. 点击失败的工作流查看日志
2. 常见问题：
   - Go 版本不兼容 → 修改 `.github/workflows/build-release.yml` 中的 `go-version`
   - Node.js 依赖安装失败 → 检查 `frontend/package.json`
   - Wails 构建失败 → 检查 `wails.json` 配置

### 找不到 Actions 标签

确保：
1. 已将 `.github/workflows/build-release.yml` 文件推送到 GitHub
2. 仓库已启用 Actions（Settings → Actions → General → Allow all actions）

### macOS 版本无法打开

macOS 用户首次打开可能提示"无法验证开发者"：
1. 右键点击应用
2. 选择"打开"
3. 点击"打开"按钮确认

或者在终端执行：
```bash
xattr -cr /path/to/ScriptManager-xxx-macos.app
```

## 总结

使用 GitHub Actions，你可以：
- ✅ 在 Windows 上获得 macOS 版本
- ✅ 完全自动化，一次配置永久使用
- ✅ 免费（公开仓库）
- ✅ 每次发布只需推送一个 tag

这是目前在 Windows 上打包 macOS 版本的**最佳方案**！
