# Build Directory

The build directory is used to house all the build files and assets for your application. 

The structure is:

* **bin** - 所有打包产物（统一放此目录，按版本命名）
* **darwin** - macOS 构建用资源
* **windows** - Windows 构建用资源

## 分版本打包（Windows + macOS）

打包脚本统一放在 **`scripts/`** 目录。在**项目根目录**执行以下脚本，会同时打出 **Windows (amd64)** 与 **macOS (universal)** 两个平台的产物，**全部落在 `build/bin/`**，按版本命名：

| 脚本 | 版本 | build/bin/ 下文件名 |
|------|------|----------------------|
| `.\scripts\build-default.ps1` 或 `./scripts/build-default.sh` | 全功能包 | `ScriptManager-全功能-windows.exe`、`ScriptManager-全功能-macos.app` |
| `.\scripts\build-account-center.ps1` 或 `./scripts/build-account-center.sh` | 账户中心包 | `ScriptManager-账户中心-windows.exe`、`ScriptManager-账户中心-macos.app` |

- **在 Windows 上**：在项目根目录执行 `.\scripts\build-account-center.ps1` 或 `.\scripts\build-default.ps1`。若本机无 macOS 交叉编译环境，可能仅生成 `.exe`，macOS 包需在 Mac 上执行对应 `.sh` 生成。
- **在 macOS 上**：在项目根目录执行 `./scripts/build-account-center.sh` 或 `./scripts/build-default.sh`，一般可同时生成 `.app` 与 `.exe`（交叉编译 Windows 通常可用）。
- 先打全功能再打账户中心（或反之），两次产物都会保留在 **同一目录** `build/bin/` 下，便于分发。

请勿使用 `go build` 直接构建，否则运行可能报 build tags 相关错误；务必通过上述脚本或 `wails build` 打包。

---

The `darwin` directory holds files specific to Mac builds.
These may be customised and used as part of the build. To return these files to the default state, simply delete them
and
build with `wails build`.

The directory contains the following files:

- `Info.plist` - the main plist file used for Mac builds. It is used when building using `wails build`.
- `Info.dev.plist` - same as the main plist file but used when building using `wails dev`.

## Windows

The `windows` directory contains the manifest and rc files used when building with `wails build`.
These may be customised for your application. To return these files to the default state, simply delete them and
build with `wails build`.

- `icon.ico` - The icon used for the application. This is used when building using `wails build`. If you wish to
  use a different icon, simply replace this file with your own. If it is missing, a new `icon.ico` file
  will be created using the `appicon.png` file in the build directory.
- `installer/*` - The files used to create the Windows installer. These are used when building using `wails build`.
- `info.json` - Application details used for Windows builds. The data here will be used by the Windows installer,
  as well as the application itself (right click the exe -> properties -> details)
- `wails.exe.manifest` - The main application manifest file.