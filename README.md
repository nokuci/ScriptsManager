# ScriptManager

基于 Wails + Vue 3 的跨平台桌面应用，支持多种数据处理和分析功能。

## 功能版本

- **全功能版**：包含所有功能（核对API-DB、文件转换、汇率计算、交易统计、数据分析、异常交易、FB消耗计算）
- **账户中心版**：仅包含账户中心相关功能（FB消耗计算等）

## 开发

### 本地开发

```bash
wails dev
```

运行后会启动 Vite 开发服务器，支持热重载。浏览器访问 http://localhost:34115 可调试。

### 配置

编辑 `wails.json` 配置项目设置。详见：https://wails.io/docs/reference/project-config

## 打包构建

### 方式 1：GitHub Actions 自动化打包（推荐）

**适用场景**：需要同时生成 Windows 和 macOS 版本，但只有 Windows 电脑。

1. 将代码推送到 GitHub
2. 创建并推送 tag：
   ```bash
   git tag v1.0.0
   git push origin v1.0.0
   ```
3. GitHub Actions 会自动构建并创建 Release，包含：
   - Windows 全功能版 `.exe`
   - Windows 账户中心版 `.exe`
   - macOS 全功能版 `.zip`
   - macOS 账户中心版 `.zip`

详见：[.github/workflows/README.md](.github/workflows/README.md)

### 方式 2：本地手动打包

**适用场景**：只需要当前平台的版本。

#### Windows 上打包

```powershell
# 全功能版
.\scripts\build-default.ps1

# 账户中心版
.\scripts\build-account-center.ps1
```

#### macOS 上打包

```bash
# 全功能版
./scripts/build-default.sh

# 账户中心版
./scripts/build-account-center.sh
```

产物输出到 `build/bin/` 目录。

详见：[scripts/README.md](scripts/README.md)

## 分权限打包方案

详细的分权限打包设计和实现方案，请参考：[docs/分权限打包方案.md](docs/分权限打包方案.md)
