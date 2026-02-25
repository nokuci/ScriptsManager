# install.ps1  (ASCII only; recommended to save as UTF-8 with BOM)
# Interactive setup for: runtime (Node.js/npm/Git), Claude Code, Codex, and env configs.
# Uses Chocolatey only. Refreshes PATH in current session. Configures npm.

$ErrorActionPreference = 'Stop'
[Net.ServicePointManager]::SecurityProtocol = [Net.SecurityProtocolType]::Tls12
$ProgressPreference = 'SilentlyContinue'

function Require-Admin {
  $p = New-Object Security.Principal.WindowsPrincipal([Security.Principal.WindowsIdentity]::GetCurrent())
  if (-not $p.IsInRole([Security.Principal.WindowsBuiltInRole]::Administrator)) {
    Write-Host "[!] Please run PowerShell as Administrator."
    exit 1
  }
}

function Get-DisplayWidth {
  param([string]$Text)
  $width = 0
  foreach ($char in $Text.ToCharArray()) {
    if ([int][char]$char -gt 127) {
      $width += 2
    } else {
      $width += 1
    }
  }
  return $width
}

function Banner {
  Clear-Host

  $maxWidth = 66

  # Header border
  Write-Host ("╔" + ("═" * $maxWidth) + "╗") -ForegroundColor Cyan

  # Top padding
  Write-Host ("║" + (" " * $maxWidth) + "║") -ForegroundColor Cyan

  # Brand name - centered and large
  $brandLine = "Code-CLI"
  $brandDispWidth = Get-DisplayWidth $brandLine
  $brandPad = [Math]::Floor(($maxWidth - $brandDispWidth) / 2)
  $brandRight = $maxWidth - $brandDispWidth - $brandPad
  Write-Host ("║" + (" " * $brandPad) + $brandLine + (" " * $brandRight) + "║") -ForegroundColor Yellow

  # Blank line
  Write-Host ("║" + (" " * $maxWidth) + "║") -ForegroundColor Cyan

  # Tagline - centered
  $tagline = "技术无壁垒，AI皆可调。"
  $taglineWidth = Get-DisplayWidth $tagline
  $taglinePad = [Math]::Floor(($maxWidth - $taglineWidth) / 2)
  $taglineRight = $maxWidth - $taglineWidth - $taglinePad
  Write-Host ("║" + (" " * $taglinePad) + $tagline + (" " * $taglineRight) + "║") -ForegroundColor Green

  # Blank line
  Write-Host ("║" + (" " * $maxWidth) + "║") -ForegroundColor Cyan

  # International site label - centered
  $intlLabel = "国际站"
  $intlLabelWidth = Get-DisplayWidth $intlLabel
  $intlLabelPad = [Math]::Floor(($maxWidth - $intlLabelWidth) / 2)
  $intlLabelRight = $maxWidth - $intlLabelWidth - $intlLabelPad
  Write-Host ("║" + (" " * $intlLabelPad) + $intlLabel + (" " * $intlLabelRight) + "║") -ForegroundColor White

  # International site URL - centered
  $intlUrl = "https://www.code-cli.com/query"
  $intlUrlWidth = Get-DisplayWidth $intlUrl
  $intlUrlPad = [Math]::Floor(($maxWidth - $intlUrlWidth) / 2)
  $intlUrlRight = $maxWidth - $intlUrlWidth - $intlUrlPad
  Write-Host ("║" + (" " * $intlUrlPad) + $intlUrl + (" " * $intlUrlRight) + "║") -ForegroundColor Cyan

  # Blank line
  Write-Host ("║" + (" " * $maxWidth) + "║") -ForegroundColor Cyan

  # Domestic site label - centered
  $domLabel = "国内站"
  $domLabelWidth = Get-DisplayWidth $domLabel
  $domLabelPad = [Math]::Floor(($maxWidth - $domLabelWidth) / 2)
  $domLabelRight = $maxWidth - $domLabelWidth - $domLabelPad
  Write-Host ("║" + (" " * $domLabelPad) + $domLabel + (" " * $domLabelRight) + "║") -ForegroundColor White

  # Domestic site URL - centered
  $domUrl = "https://www.code-cli.cn/query"
  $domUrlWidth = Get-DisplayWidth $domUrl
  $domUrlPad = [Math]::Floor(($maxWidth - $domUrlWidth) / 2)
  $domUrlRight = $maxWidth - $domUrlWidth - $domUrlPad
  Write-Host ("║" + (" " * $domUrlPad) + $domUrl + (" " * $domUrlRight) + "║") -ForegroundColor Cyan

  # Blank line
  Write-Host ("║" + (" " * $maxWidth) + "║") -ForegroundColor Cyan

  # Footer border
  Write-Host ("╚" + ("═" * $maxWidth) + "╝") -ForegroundColor Cyan

  Write-Host ""
}

function Ensure-Choco {
  # 检查 choco 命令是否存在
  if (Get-Command choco -ErrorAction SilentlyContinue) {
    Write-Host "[OK] Chocolatey already installed" -ForegroundColor Green
    return
  }

  # 检查 Chocolatey 安装目录
  $chocoPath = "C:\ProgramData\chocolatey\bin\choco.exe"
  if (Test-Path $chocoPath) {
    Write-Host "[OK] Chocolatey found at $chocoPath" -ForegroundColor Green
    # 刷新 PATH 以包含 Chocolatey
    $env:Path += ";C:\ProgramData\chocolatey\bin"
    return
  }

  Write-Host "[*] Installing Chocolatey..." -ForegroundColor Cyan
  Set-ExecutionPolicy Bypass -Scope Process -Force
  iex ((New-Object System.Net.WebClient).DownloadString('https://community.chocolatey.org/install.ps1'))

  # 安装后验证
  if (Test-Path $chocoPath) {
    Write-Host "[OK] Chocolatey installed successfully" -ForegroundColor Green
    $env:Path += ";C:\ProgramData\chocolatey\bin"
  } else {
    Write-Host "[!] Chocolatey installation may have failed" -ForegroundColor Yellow
  }
}

function Add-To-MachinePath {
  param([string[]]$Paths)
  $machinePath = [Environment]::GetEnvironmentVariable("Path","Machine")
  $updated = $machinePath
  foreach ($p in $Paths) {
    if ((Test-Path $p) -and ($updated -notmatch [Regex]::Escape([Regex]::Escape($p)))) {
      $updated = "$updated;$p"
      Write-Host "[*] Added to Machine PATH: $p"
    }
  }
  if ($updated -ne $machinePath) {
    [Environment]::SetEnvironmentVariable("Path", $updated, "Machine")
  }
}

function Refresh-Path-For-Session {
  Write-Host "[*] Refreshing PATH for current session..."
  $machinePath = [Environment]::GetEnvironmentVariable("Path","Machine")
  $userPath    = [Environment]::GetEnvironmentVariable("Path","User")
  $extra = @()
  if (Test-Path "C:\Program Files\nodejs") { $extra += "C:\Program Files\nodejs" }
  $chocoBin = Join-Path $env:ProgramData "chocolatey\bin"
  if (Test-Path $chocoBin) { $extra += $chocoBin }
  $env:Path = ($extra + $machinePath.Split(';') + $userPath.Split(';') |
    Where-Object { $_ -and $_.Trim() -ne "" } | Select-Object -Unique) -join ';'
}

function Configure-Npm {
  try {
    Write-Host "[*] Configuring npm..."
    npm config set script-shell "powershell.exe" | Out-Null
    npm config set ignore-scripts false | Out-Null
    npm config set fund false | Out-Null
    npm config set audit false | Out-Null
  } catch {
    Write-Host "[!] npm not ready yet."
  }
}

function Install-Runtime {
  Require-Admin
  Write-Host ""
  Write-Host "╔════════════════════════════════════════════════════╗" -ForegroundColor Cyan
  Write-Host "║  Step 1: Checking Chocolatey                       ║" -ForegroundColor Cyan
  Write-Host "╚════════════════════════════════════════════════════╝" -ForegroundColor Cyan
  Ensure-Choco

  Write-Host ""
  Write-Host "╔════════════════════════════════════════════════════╗" -ForegroundColor Cyan
  Write-Host "║  Step 2: Checking Node.js                          ║" -ForegroundColor Cyan
  Write-Host "╚════════════════════════════════════════════════════╝" -ForegroundColor Cyan

  $nodeExe = "C:\Program Files\nodejs\node.exe"
  if (Test-Path $nodeExe) {
    Write-Host "[OK] Node.js already installed" -ForegroundColor Green
  } else {
    Write-Host "[*] Node.js not found at default location" -ForegroundColor Yellow
    Write-Host "[*] Installing Node.js LTS via Chocolatey..." -ForegroundColor Cyan
    Write-Host "[DEBUG] Using official Chocolatey source" -ForegroundColor Gray
    choco install nodejs-lts -y --source="'https://community.chocolatey.org/api/v2/'"
    Write-Host "[DEBUG] Chocolatey exit code: $LASTEXITCODE" -ForegroundColor Gray

    if ($LASTEXITCODE -ne 0) {
      Write-Host "[!] Installation attempt 1 failed, trying with --force..." -ForegroundColor Yellow
      choco install nodejs-lts -y --force --source="'https://community.chocolatey.org/api/v2/'"
      Write-Host "[DEBUG] Chocolatey --force exit code: $LASTEXITCODE" -ForegroundColor Gray
    }

    # 等待几秒让文件系统同步
    Write-Host "[*] Waiting for installation to complete..." -ForegroundColor Cyan
    Start-Sleep -Seconds 3
  }

  Write-Host ""
  Write-Host "╔════════════════════════════════════════════════════╗" -ForegroundColor Cyan
  Write-Host "║  Step 3: Checking Git                              ║" -ForegroundColor Cyan
  Write-Host "╚════════════════════════════════════════════════════╝" -ForegroundColor Cyan

  $gitExe = "C:\Program Files\Git\cmd\git.exe"
  if (Test-Path $gitExe) {
    Write-Host "[OK] Git already installed" -ForegroundColor Green
  } else {
    Write-Host "[*] Git not found at default location" -ForegroundColor Yellow
    Write-Host "[*] Installing Git via Chocolatey..." -ForegroundColor Cyan
    Write-Host "[DEBUG] Using official Chocolatey source" -ForegroundColor Gray
    choco install git -y --source="'https://community.chocolatey.org/api/v2/'"
    Write-Host "[DEBUG] Chocolatey exit code: $LASTEXITCODE" -ForegroundColor Gray

    if ($LASTEXITCODE -ne 0) {
      Write-Host "[!] Installation attempt 1 failed, trying with --force..." -ForegroundColor Yellow
      choco install git -y --force --source="'https://community.chocolatey.org/api/v2/'"
      Write-Host "[DEBUG] Chocolatey --force exit code: $LASTEXITCODE" -ForegroundColor Gray
    }

    # 等待几秒让文件系统同步
    Write-Host "[*] Waiting for installation to complete..." -ForegroundColor Cyan
    Start-Sleep -Seconds 3
  }

  Write-Host ""
  Write-Host "[DEBUG] 正在搜索实际的安装位置... (Searching for actual installation paths...)" -ForegroundColor Gray
  Write-Host ""

  # 搜索 Node.js 的实际位置
  Write-Host "[DEBUG] 搜索 node.exe..." -ForegroundColor Gray
  $nodeLocations = @(
    "C:\Program Files\nodejs\node.exe",
    "C:\Program Files (x86)\nodejs\node.exe",
    "$env:ProgramFiles\nodejs\node.exe",
    "${env:ProgramFiles(x86)}\nodejs\node.exe"
  )

  $foundNode = $null
  foreach ($path in $nodeLocations) {
    if (Test-Path $path) {
      $foundNode = $path
      Write-Host "[DEBUG] 找到 Node.js at: $path" -ForegroundColor Gray
      break
    }
  }

  # 搜索 Git 的实际位置
  Write-Host "[DEBUG] 搜索 git.exe..." -ForegroundColor Gray
  $gitLocations = @(
    "C:\Program Files\Git\cmd\git.exe",
    "C:\Program Files (x86)\Git\cmd\git.exe",
    "$env:ProgramFiles\Git\cmd\git.exe",
    "${env:ProgramFiles(x86)}\Git\cmd\git.exe"
  )

  $foundGit = $null
  foreach ($path in $gitLocations) {
    if (Test-Path $path) {
      $foundGit = $path
      Write-Host "[DEBUG] 找到 Git at: $path" -ForegroundColor Gray
      break
    }
  }

  Write-Host ""
  Write-Host "[DEBUG] 搜索结果:" -ForegroundColor Gray
  if ($foundNode) {
    Write-Host "[DEBUG] Node.js: 找到" -ForegroundColor Gray
  } else {
    Write-Host "[DEBUG] Node.js: 未找到 - 强制重装 (using official source)..." -ForegroundColor Gray
    Write-Host "[*] 强制重新安装 Node.js..." -ForegroundColor Yellow
    choco uninstall nodejs-lts -y
    Start-Sleep -Seconds 2
    choco install nodejs-lts -y --force --source="'https://community.chocolatey.org/api/v2/'"
    Write-Host "[DEBUG] 强制安装 Node.js 完成" -ForegroundColor Gray

    # 再次搜索
    foreach ($path in $nodeLocations) {
      if (Test-Path $path) {
        $foundNode = $path
        Write-Host "[DEBUG] 强制安装后找到 Node.js at: $path" -ForegroundColor Gray
        break
      }
    }
  }

  if ($foundGit) {
    Write-Host "[DEBUG] Git: 找到" -ForegroundColor Gray
  } else {
    Write-Host "[DEBUG] Git: 未找到 - 强制重装 (using official source)..." -ForegroundColor Gray
    Write-Host "[*] 强制重新安装 Git..." -ForegroundColor Yellow
    choco uninstall git -y
    Start-Sleep -Seconds 2
    choco install git -y --force --source="'https://community.chocolatey.org/api/v2/'"
    Write-Host "[DEBUG] 强制安装 Git 完成" -ForegroundColor Gray

    # 再次搜索
    foreach ($path in $gitLocations) {
      if (Test-Path $path) {
        $foundGit = $path
        Write-Host "[DEBUG] 强制安装后找到 Git at: $path" -ForegroundColor Gray
        break
      }
    }
  }

  Write-Host ""
  Write-Host "[DEBUG] 最终搜索结果:" -ForegroundColor Gray
  if ($foundNode) {
    Write-Host "[OK] Node.js: 已找到 at $foundNode" -ForegroundColor Green
  } else {
    Write-Host "[!] Node.js: 仍未找到" -ForegroundColor Red
  }

  if ($foundGit) {
    Write-Host "[OK] Git: 已找到 at $foundGit" -ForegroundColor Green
  } else {
    Write-Host "[!] Git: 仍未找到" -ForegroundColor Red
  }

  $nodePath = "C:\Program Files\nodejs"
  $gitPath = "C:\Program Files\Git\cmd"
  $chocoBin = Join-Path $env:ProgramData "chocolatey\bin"

  Write-Host "[*] Adding paths to system environment..." -ForegroundColor Cyan
  Add-To-MachinePath -Paths @($nodePath, $gitPath, $chocoBin)

  # 强制刷新 PATH
  Write-Host "[*] Refreshing PATH for current session..." -ForegroundColor Cyan
  $machinePath = [Environment]::GetEnvironmentVariable("Path","Machine")
  $userPath = [Environment]::GetEnvironmentVariable("Path","User")
  $env:Path = "$nodePath;$gitPath;$chocoBin;$machinePath;$userPath"

  Write-Host "[*] Configuring npm..." -ForegroundColor Cyan
  Configure-Npm

  Write-Host ""
  Write-Host "╔════════════════════════════════════════════════════╗" -ForegroundColor Green
  Write-Host "║     运行时环境安装完成 (Runtime installation OK)    ║" -ForegroundColor Green
  Write-Host "╚════════════════════════════════════════════════════╝" -ForegroundColor Green

  # 验证安装
  Write-Host ""
  Write-Host "[*] Verifying installations..." -ForegroundColor Cyan
  Write-Host ""

  $allGood = $true

  # ========== 调试日志：显示搜索的路径 ==========
  Write-Host "[DEBUG] 搜索 Node.js 的路径列表:" -ForegroundColor Gray
  Write-Host "        $nodePath\node.exe" -ForegroundColor Gray

  # 检查 Node.js
  if (Test-Path "$nodePath\node.exe") {
    Write-Host "[DEBUG] 找到了 Node.js" -ForegroundColor Gray
    try {
      $nodeVer = & "$nodePath\node.exe" -v
      Write-Host "[OK] Node.js: $nodeVer" -ForegroundColor Green
    } catch {
      Write-Host "[!] Node.js found but cannot execute: $_" -ForegroundColor Yellow
      $allGood = $false
    }
  } else {
    Write-Host "[DEBUG] 未找到 Node.js at $nodePath\node.exe" -ForegroundColor Gray
    Write-Host "[!] Node.js binary not found at $nodePath" -ForegroundColor Yellow
    Write-Host "[*] 检查替代路径... (Checking alternative paths...)" -ForegroundColor Cyan

    # 尝试从 PATH 中查找
    try {
      $nodePath_alt = Get-Command node -ErrorAction Stop | Select-Object -ExpandProperty Source
      Write-Host "[DEBUG] 从 PATH 找到 Node.js: $nodePath_alt" -ForegroundColor Gray
      $nodeVer = & $nodePath_alt -v
      Write-Host "[OK] Node.js (from PATH): $nodeVer" -ForegroundColor Green
    } catch {
      Write-Host "[!] 无法从 PATH 找到 Node.js" -ForegroundColor Yellow
      Write-Host "[DEBUG] 错误: $_" -ForegroundColor Gray
      $allGood = $false
    }
  }

  Write-Host ""
  Write-Host "[DEBUG] 搜索 npm 的路径列表:" -ForegroundColor Gray
  Write-Host "        $nodePath\npm.cmd" -ForegroundColor Gray

  # 检查 npm
  if (Test-Path "$nodePath\npm.cmd") {
    Write-Host "[DEBUG] 找到了 npm" -ForegroundColor Gray
    try {
      $npmVer = & "$nodePath\npm.cmd" -v
      Write-Host "[OK] npm: $npmVer" -ForegroundColor Green
    } catch {
      Write-Host "[!] npm found but cannot execute: $_" -ForegroundColor Yellow
      $allGood = $false
    }
  } else {
    Write-Host "[DEBUG] 未找到 npm at $nodePath\npm.cmd" -ForegroundColor Gray
    Write-Host "[!] npm binary not found at $nodePath" -ForegroundColor Yellow
    Write-Host "[*] 检查替代路径... (Checking alternative paths...)" -ForegroundColor Cyan

    try {
      $npmPath_alt = Get-Command npm -ErrorAction Stop | Select-Object -ExpandProperty Source
      Write-Host "[DEBUG] 从 PATH 找到 npm: $npmPath_alt" -ForegroundColor Gray
      $npmVer = & $npmPath_alt -v
      Write-Host "[OK] npm (from PATH): $npmVer" -ForegroundColor Green
    } catch {
      Write-Host "[!] 无法从 PATH 找到 npm" -ForegroundColor Yellow
      Write-Host "[DEBUG] 错误: $_" -ForegroundColor Gray
      $allGood = $false
    }
  }

  Write-Host ""
  Write-Host "[DEBUG] 搜索 Git 的路径列表:" -ForegroundColor Gray
  Write-Host "        $gitPath\git.exe" -ForegroundColor Gray

  # 检查 Git
  if (Test-Path "$gitPath\git.exe") {
    Write-Host "[DEBUG] 找到了 Git" -ForegroundColor Gray
    try {
      $gitVer = & "$gitPath\git.exe" --version
      Write-Host "[OK] Git: $gitVer" -ForegroundColor Green
    } catch {
      Write-Host "[!] Git found but cannot execute: $_" -ForegroundColor Yellow
      $allGood = $false
    }
  } else {
    Write-Host "[DEBUG] 未找到 Git at $gitPath\git.exe" -ForegroundColor Gray
    Write-Host "[!] Git binary not found at $gitPath" -ForegroundColor Yellow
    Write-Host "[*] 检查替代路径... (Checking alternative paths...)" -ForegroundColor Cyan

    try {
      $gitPath_alt = Get-Command git -ErrorAction Stop | Select-Object -ExpandProperty Source
      Write-Host "[DEBUG] 从 PATH 找到 Git: $gitPath_alt" -ForegroundColor Gray
      $gitVer = & $gitPath_alt --version
      Write-Host "[OK] Git (from PATH): $gitVer" -ForegroundColor Green
    } catch {
      Write-Host "[!] 无法从 PATH 找到 Git" -ForegroundColor Yellow
      Write-Host "[DEBUG] 错误: $_" -ForegroundColor Gray
      $allGood = $false
    }
  }

  Write-Host ""
  Write-Host "[DEBUG] 当前 PATH 环境变量:" -ForegroundColor Gray
  $env:Path.Split(';') | Where-Object { $_ -match '(nodejs|git|chocolatey)' } | ForEach-Object {
    Write-Host "        $_" -ForegroundColor Gray
  }

  Write-Host ""
  if ($allGood) {
    Write-Host "[OK] 所有依赖都已正确安装！(All dependencies installed successfully!)" -ForegroundColor Green
  } else {
    Write-Host "[!] 部分依赖未找到。检查上面的 DEBUG 日志。(Check DEBUG logs above)" -ForegroundColor Yellow
    Write-Host "[*] 请截图上面的调试信息，查看实际安装位置" -ForegroundColor Yellow
    Write-Host "[*] Please screenshot the DEBUG info above to see actual installation paths" -ForegroundColor Yellow
  }
}

function Npm-Global-Install {
  param([Parameter(Mandatory=$true)][string]$Pkg)
  if (-not (Get-Command npm -ErrorAction SilentlyContinue)) {
    Write-Host "[x] npm not found. Please run option 1 first."
    return
  }
  Write-Host "[*] npm install -g $Pkg ..."
  npm install -g $Pkg
  Write-Host "[*] Done."
}

# FIXED: safe env var setter using EnvironmentVariableTarget + process refresh
function Set-Env-Var {
  param(
    [Parameter(Mandatory=$true)][string]$Name,
    [Parameter(Mandatory=$true)][string]$Value,
    [ValidateSet("Machine","User")][string]$Scope = "Machine"
  )

  $target = if ($Scope -eq "Machine") {
    [System.EnvironmentVariableTarget]::Machine
  } else {
    [System.EnvironmentVariableTarget]::User
  }

  try {
    [System.Environment]::SetEnvironmentVariable($Name, $Value, $target)
  } catch {
    Write-Host ("[!] Failed to set {0} at {1}: {2}" -f $Name, $Scope, $_.Exception.Message)
    if ($Scope -eq "Machine") {
      try {
        [System.Environment]::SetEnvironmentVariable($Name, $Value, [System.EnvironmentVariableTarget]::User)
        $Scope = "User"
      } catch {
        Write-Host ("[x] Failed to set env var {0} at User too: {1}" -f $Name, $_.Exception.Message)
        return
      }
    }
  }

  # 让当前会话立刻可用
  [System.Environment]::SetEnvironmentVariable($Name, $Value, [System.EnvironmentVariableTarget]::Process)
  Write-Host ("[OK] Set {0} env var: {1}" -f $Scope, $Name)
}

function Configure-Claude-Env {
  Require-Admin
  $base = Read-Host "Enter ANTHROPIC_BASE_URL (blank to skip)"
  $key  = Read-Host "Enter ANTHROPIC_API_KEY (blank to skip)"
  if (-not [string]::IsNullOrWhiteSpace($base)) { Set-Env-Var -Name "ANTHROPIC_BASE_URL" -Value $base -Scope "Machine" }
  if (-not [string]::IsNullOrWhiteSpace($key))  { Set-Env-Var -Name "ANTHROPIC_API_KEY"  -Value $key  -Scope "Machine" }
  Write-Host "[*] Claude Code env done."
}

function Configure-Codex-Env {
  Require-Admin
  $base = Read-Host "Enter Codex base_url (default https://www.code-cli.cn/api/codex)"
  if ([string]::IsNullOrWhiteSpace($base)) { $base = "https://www.code-cli.cn/api/codex" }
  $key  = Read-Host "Enter CODE_CLI_API_KEY (required)"
  if ([string]::IsNullOrWhiteSpace($key)) {
    Write-Host "[x] CODE_CLI_API_KEY is required. Aborted."
    return
  }

  # only set CODE_CLI_API_KEY as env var
  Set-Env-Var -Name "CODE_CLI_API_KEY" -Value $key -Scope "Machine"

  # ensure ~/.codex exists
  $codexDir = Join-Path $env:USERPROFILE ".codex"
  if (-not (Test-Path $codexDir)) {
    New-Item -ItemType Directory -Path $codexDir | Out-Null
    Write-Host "[*] Created directory: $codexDir"
  } else {
    Write-Host "[*] Found directory: $codexDir"
  }

  # auth.json (using UTF-8 without BOM)
  $authJson = @'
{
  "OPENAI_API_KEY": null
}
'@
  $authPath = Join-Path $codexDir "auth.json"
  Write-UTF8-NoBOM -FilePath $authPath -Content $authJson
  Write-Host "[OK] Wrote: $authPath"

  # config.toml (inject user-provided base_url, using UTF-8 without BOM)
  $configToml = @"
windows_wsl_setup_acknowledged = true
model_provider = "code-cli"
model = "gpt-5-codex"
model_reasoning_effort = "high"
disable_response_storage = true
preferred_auth_method = "apikey"
[model_providers.code-cli]
name = "code-cli"
base_url = "$base"
wire_api = "responses"
requires_openai_auth = true
env_key = "CODE_CLI_API_KEY"
"@
  $configPath = Join-Path $codexDir "config.toml"
  Write-UTF8-NoBOM -FilePath $configPath -Content $configToml
  Write-Host "[OK] Wrote: $configPath"
  Write-Host "[*] Codex env done."
}

function Write-UTF8-NoBOM {
  param([string]$FilePath, [string]$Content)
  # 不使用 BOM 的 UTF-8 编码
  $utf8NoBom = New-Object System.Text.UTF8Encoding $false
  [System.IO.File]::WriteAllText($FilePath, $Content, $utf8NoBom)
}

function Fix-Claude-Connection-Error {
  $claudeConfigPath = Join-Path $env:USERPROFILE ".claude.json"
  $backupPath = Join-Path $env:USERPROFILE ".claude.json.backup"
  $tempPath = Join-Path $env:USERPROFILE ".claude.json.tmp"

  Write-Host "[*] 开始修复 Claude 配置... (Starting Claude config fix...)" -ForegroundColor Cyan

  if (-not (Test-Path $claudeConfigPath)) {
    Write-Host "[!] 未找到 .claude.json 文件 (File not found)" -ForegroundColor Yellow
    Write-Host "[*] 正在创建新配置... (Creating new config...)"

    $initialConfig = @{
      "hasCompletedOnboarding" = $true
    }
    $initialJson = $initialConfig | ConvertTo-Json -Depth 100
    Write-UTF8-NoBOM -FilePath $claudeConfigPath -Content $initialJson
    Write-Host "[OK] 配置文件已创建 (Config file created)" -ForegroundColor Green
    return
  }

  Write-Host "[*] 发现 .claude.json，正在修复... (Found .claude.json, fixing...)"

  try {
    # 先创建备份
    Copy-Item -Path $claudeConfigPath -Destination $backupPath -Force
    Write-Host "[*] 备份文件已创建: $backupPath" -ForegroundColor Cyan

    # 读取原始内容
    $rawContent = Get-Content -Path $claudeConfigPath -Raw
    Write-Host "[*] 文件大小: $($rawContent.Length) 字符"

    # 尝试解析 JSON
    $config = $rawContent | ConvertFrom-Json -ErrorAction Stop

    # 确保是对象
    if ($null -eq $config) {
      Write-Host "[!] JSON 解析结果为空，创建新对象" -ForegroundColor Yellow
      $config = @{}
    }

    # 检查并更新 hasCompletedOnboarding
    if ($config.PSObject.Properties.Name -contains "hasCompletedOnboarding") {
      Write-Host "[*] hasCompletedOnboarding 已存在: $($config.hasCompletedOnboarding)" -ForegroundColor Cyan
    } else {
      Write-Host "[*] 添加 hasCompletedOnboarding 键..."
    }

    # 使用 Add-Member 添加或更新属性
    $config | Add-Member -MemberType NoteProperty -Name "hasCompletedOnboarding" -Value $true -Force

    # 生成新 JSON（使用临时文件保证原子性）
    $newJson = $config | ConvertTo-Json -Depth 100 -Compress:$false
    Write-UTF8-NoBOM -FilePath $tempPath -Content $newJson

    # 验证新文件是否有效
    $testRead = Get-Content -Path $tempPath -Raw | ConvertFrom-Json -ErrorAction Stop
    Write-Host "[*] 新配置验证成功 (New config validated)" -ForegroundColor Cyan

    # 原子替换
    Move-Item -Path $tempPath -Destination $claudeConfigPath -Force

    Write-Host "[OK] 配置已成功更新！(Config updated successfully!)" -ForegroundColor Green

  } catch {
    Write-Host "[!] 修改失败: $($_.Exception.Message)" -ForegroundColor Red

    # 清理临时文件
    if (Test-Path $tempPath) {
      Remove-Item -Path $tempPath -Force -ErrorAction SilentlyContinue
    }

    Write-Host "[!] 尝试使用最小化配置作为备选... (Trying minimal config as fallback...)" -ForegroundColor Yellow

    try {
      $minimalConfig = @{
        "hasCompletedOnboarding" = $true
      }
      $minimalJson = $minimalConfig | ConvertTo-Json -Depth 100
      Write-UTF8-NoBOM -FilePath $claudeConfigPath -Content $minimalJson

      # 验证最小化配置
      Get-Content -Path $claudeConfigPath -Raw | ConvertFrom-Json -ErrorAction Stop | Out-Null
      Write-Host "[OK] 已使用最小化配置 (Minimal config created)" -ForegroundColor Green
      Write-Host "[!] 警告: 原始数据已备份至: $backupPath" -ForegroundColor Yellow

    } catch {
      Write-Host "[!] 失败: 无法写入配置文件。请检查文件权限。(Cannot write config. Check permissions.)" -ForegroundColor Red
      Write-Host "[*] 原始备份位置: $backupPath" -ForegroundColor Cyan
    }
  }

  Write-Host "[*] 配置文件位置: $claudeConfigPath" -ForegroundColor Cyan
  Write-Host ""
}

function Pause {
  Read-Host "Press Enter to continue..."
}

# MAIN LOOP
Require-Admin
while ($true) {
  Banner
  Write-Host "请选择一个选项 (Select an option):" -ForegroundColor Green
  Write-Host "  1) 安装运行时环境 (Install runtime - Node.js / npm / Git)" -ForegroundColor White
  Write-Host "  2) 安装 Claude Code (npm -g @anthropic-ai/claude-code)" -ForegroundColor White
  Write-Host "  3) 安装 Codex (npm -g @openai/codex)" -ForegroundColor White
  Write-Host "  4) 配置 Claude Code 环境 (ANTHROPIC_BASE_URL / ANTHROPIC_API_KEY)" -ForegroundColor White
  Write-Host "  5) 配置 Codex 环境 (base_url / CODE_CLI_API_KEY; write ~/.codex files)" -ForegroundColor White
  Write-Host "  6) 修复连接错误 (Fix ERR_BAD_REQUEST - Claude Code connection error)" -ForegroundColor White
  Write-Host "  0) 退出 (Exit)" -ForegroundColor White
  Write-Host ""
  $c = Read-Host "请输入数字 (Enter number)"
  switch ($c) {
    '1' { Install-Runtime; Pause }
    '2' { Npm-Global-Install -Pkg "@anthropic-ai/claude-code"; Pause }
    '3' { Npm-Global-Install -Pkg "@openai/codex"; Pause }
    '4' { Configure-Claude-Env; Pause }
    '5' { Configure-Codex-Env; Pause }
    '6' { Fix-Claude-Connection-Error; Pause }
    '0' { Write-Host "再见! (Bye.)" -ForegroundColor Green; break }
    default { Write-Host "无效的选择。请重新输入。(Invalid choice. Please try again.)" -ForegroundColor Yellow; Pause }
  }
}