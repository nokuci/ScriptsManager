# 打包方案更新日志

## 2026-02-25 - 完成 Windows 上打包 macOS 方案

### 🎯 目标

在 Windows 上实现分权限打包 Windows 和 macOS 可执行文件。

### ✅ 已完成的工作

#### 1. 清理打包脚本
- ✅ 删除不必要的 `.cmd` 文件
- ✅ 保留 `.ps1`（Windows）和 `.sh`（macOS）脚本
- ✅ 优化脚本输出信息，更清晰易懂

#### 2. 更新 PowerShell 脚本
- ✅ `scripts/build-default.ps1` - 只打包 Windows 全功能版
- ✅ `scripts/build-account-center.ps1` - 只打包 Windows 账户中心版
- ✅ 移除失败的 macOS 交叉编译尝试
- ✅ 添加清晰的提示信息

#### 3. 创建 GitHub Actions 自动化方案
- ✅ `.github/workflows/build-release.yml` - 自动化构建工作流
  - 支持推送 tag 自动触发
  - 支持手动触发
  - 并行构建 Windows 和 macOS 版本
  - 自动创建 GitHub Release
  - 自动上传所有安装包
- ✅ `.github/workflows/README.md` - 工作流说明文档

#### 4. 完善文档
- ✅ `README.md` - 更新项目主文档
- ✅ `scripts/README.md` - 更新脚本使用说明
- ✅ `docs/GitHub-Actions使用指南.md` - 详细的 GitHub Actions 教程
- ✅ `docs/快速开始.md` - 快速上手指南

### 📁 文件结构

```
ScriptManager/
├── .github/
│   └── workflows/
│       ├── build-release.yml          # GitHub Actions 工作流
│       └── README.md                  # 工作流说明
├── scripts/
│   ├── build-default.ps1              # Windows 全功能版打包
│   ├── build-account-center.ps1       # Windows 账户中心版打包
│   ├── build-default.sh               # macOS 全功能版打包
│   ├── build-account-center.sh        # macOS 账户中心版打包
│   └── README.md                      # 脚本使用说明
├── docs/
│   ├── 分权限打包方案.md              # 技术方案文档
│   ├── GitHub-Actions使用指南.md      # GitHub Actions 教程
│   └── 快速开始.md                    # 快速上手指南
└── README.md                          # 项目主文档
```

### 🚀 使用方法

#### 方案 1：GitHub Actions（推荐）

```bash
# 1. 推送代码到 GitHub
git remote add github https://github.com/你的用户名/script-manager.git
git push github main

# 2. 创建并推送 tag
git tag v1.0.0
git push github v1.0.0

# 3. 等待 10-15 分钟，自动生成 4 个文件：
#    - ScriptManager-全功能-windows.exe
#    - ScriptManager-账户中心-windows.exe
#    - ScriptManager-全功能-macos.zip
#    - ScriptManager-账户中心-macos.zip
```

#### 方案 2：本地打包（仅 Windows）

```powershell
# 全功能版
.\scripts\build-default.ps1

# 账户中心版
.\scripts\build-account-center.ps1
```

### 📊 方案对比

| 方案 | Windows 版本 | macOS 版本 | 难度 | 费用 |
|------|-------------|-----------|------|------|
| GitHub Actions | ✅ | ✅ | ⭐ 简单 | 免费（公开仓库） |
| 本地 PowerShell | ✅ | ❌ | ⭐ 简单 | 免费 |
| 本地 + 租 Mac | ✅ | ✅ | ⭐⭐ 中等 | 付费 |
| Docker + OSXCross | ❌ | ❌ | ⭐⭐⭐⭐⭐ 极难 | 免费但不可行 |

### 🎓 技术要点

#### 为什么不能在 Windows 上直接打包 macOS？

Wails 框架的限制：
1. **CGO 依赖**：Wails 使用 C 语言绑定
2. **平台特定库**：
   - Windows 使用 WebView2
   - macOS 使用 WebKit
3. **无法交叉编译**：这些系统库无法在 Windows 上编译为 macOS 版本

#### GitHub Actions 如何解决？

1. **云主机**：GitHub 提供免费的 macOS 云主机（`macos-latest`）
2. **并行构建**：Windows 和 macOS 版本同时在各自平台上构建
3. **自动化**：推送 tag 即可触发，无需手动操作

### 📝 注意事项

1. **环境变量**：通过 `VITE_APP_PROFILE` 控制功能版本
   - `default` - 全功能版
   - `account_center` - 账户中心版

2. **产物命名**：
   - Windows：`ScriptManager-{版本}-windows.exe`
   - macOS：`ScriptManager-{版本}-macos.app`（打包为 zip）

3. **GitHub Actions 限制**：
   - 公开仓库：完全免费，无限制
   - 私有仓库：每月 2000 分钟免费额度
   - macOS 构建消耗倍率：10x

### 🔗 相关文档

- [快速开始](docs/快速开始.md) - 5 分钟上手
- [GitHub Actions 使用指南](docs/GitHub-Actions使用指南.md) - 详细教程
- [脚本使用说明](scripts/README.md) - 本地打包方法
- [分权限打包方案](docs/分权限打包方案.md) - 技术实现

### 🎉 总结

通过 GitHub Actions，成功实现了：
- ✅ 在 Windows 上获得 macOS 版本
- ✅ 完全自动化的打包流程
- ✅ 免费且可靠的解决方案
- ✅ 一次配置，永久使用

**这是目前在 Windows 上打包 macOS 版本的最佳方案！**
