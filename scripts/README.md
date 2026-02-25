# 打包脚本

本目录包含分版本、多平台的打包脚本，**产物统一输出到项目根目录下的 `build/bin/`**。

## ⚠️ 重要说明

**Wails 不支持交叉编译**，需要在对应平台上打包：
- Windows 版本 → 在 Windows 上使用 `.ps1` 脚本打包
- macOS 版本 → 在 macOS 上使用 `.sh` 脚本打包

## Windows 上如何执行

在项目根目录打开 PowerShell，执行：

```powershell
# 打包全功能版（仅 Windows）
.\scripts\build-default.ps1

# 打包账户中心版（仅 Windows）
.\scripts\build-account-center.ps1
```

或先 `cd scripts` 再执行 `.\build-default.ps1` / `.\build-account-center.ps1`。

**注意**：不要在 PowerShell 中运行 `.sh` 文件（那是 Bash 脚本，只能在 macOS/Linux 上运行）。

## macOS / Linux 上如何执行

在项目根目录执行：

```bash
# 打包全功能版（仅 macOS）
./scripts/build-default.sh

# 打包账户中心版（仅 macOS）
./scripts/build-account-center.sh
```

或先 `cd scripts` 再执行 `./build-default.sh` / `./build-account-center.sh`。

## 脚本与产物对应

| 平台 | 脚本 | 版本 | build/bin/ 下产物 |
|------|------|------|-------------------|
| Windows | build-default.ps1 | 全功能 | ScriptManager-全功能-windows.exe |
| Windows | build-account-center.ps1 | 账户中心 | ScriptManager-账户中心-windows.exe |
| macOS | build-default.sh | 全功能 | ScriptManager-全功能-macos.app |
| macOS | build-account-center.sh | 账户中心 | ScriptManager-账户中心-macos.app |

## 完整打包流程

如需获得两个平台的完整版本：

1. **在 Windows 上**：运行 `.ps1` 脚本，生成 Windows 的 `.exe` 文件
2. **在 macOS 上**：运行 `.sh` 脚本，生成 macOS 的 `.app` 文件
3. 将两个平台的产物合并到同一个 `build/bin/` 目录

## 在 Windows 上获得 macOS 版本

由于 Wails 不支持交叉编译，如果你只有 Windows 电脑但需要 macOS 版本，有以下方案：

### 方案 1：GitHub Actions 自动化打包（强烈推荐）

使用 GitHub 的免费云主机自动构建两个平台的版本。

**优点**：
- ✅ 完全免费（公开仓库）
- ✅ 全自动，一次配置永久使用
- ✅ 同时生成 Windows 和 macOS 版本

**使用方法**：
1. 将代码推送到 GitHub
2. 推送 tag 即可触发自动构建：
   ```bash
   git tag v1.0.0
   git push github v1.0.0
   ```

详细教程：[docs/GitHub-Actions使用指南.md](../docs/GitHub-Actions使用指南.md)

### 方案 2：租用 macOS 云主机

使用 MacStadium、MacinCloud 等服务按小时租用 Mac 进行打包（需付费）。

### 方案 3：借用朋友的 Mac

在朋友的 Mac 上运行 `./scripts/build-*.sh` 脚本。
