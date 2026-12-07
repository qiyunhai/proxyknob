<div align="center">

<img src="docs/logo/logo.svg" alt="ProxyKnob logo" width="128" height="128">

# ProxyKnob

**Turn the knob: route your whole system through a LAN proxy node — or flip back to direct. One click.**

一键把系统代理指向局域网代理节点，或切回直连。跨平台桌面应用，基于 Wails（Go + Vue 3）。

[![License: MIT](https://img.shields.io/badge/License-MIT-blue.svg)](LICENSE)
[![Platform](https://img.shields.io/badge/platform-Windows%20%7C%20macOS%20%7C%20Linux-lightgrey.svg)](#各平台生效机制)
[![Go](https://img.shields.io/badge/go-1.26%2B-00ADD8.svg)](https://go.dev)
[![Wails](https://img.shields.io/badge/wails-v2-red.svg)](https://wails.io)

<img src="docs/screenshots/compare.png" alt="ProxyKnob 开启系统代理后的界面：连通性卡片并排对比经代理与直连的延迟、出口 IP 和归属地" width="820">

</div>

---

## English

ProxyKnob is a small cross-platform desktop app that points your **system proxy** at a proxy node
running on another machine on your LAN (Clash / Mihomo / sing-box, anything exposing an HTTP or
SOCKS5 port), and switches back to a direct connection whenever you want.

No editing config files, no digging through OS network settings. Fill in an IP and a port once,
then it's two buttons: **Enable system proxy** / **Switch back to direct**.

**Why not just use the proxy client's own UI?** Many proxy clients run on a different machine
(a home server, a router, another desktop). This machine has no client of its own — so you need
something to point the OS at that node.

**Highlights**

- One-click on / off, config persisted between runs
- Native mechanism per platform: Windows registry + WinINet refresh, macOS `networksetup`,
  Linux `gsettings` (GNOME) / `kwriteconfig` (KDE)
- HTTP, SOCKS5, or mixed ports (Clash's `7897` is a mixed port)
- **Verifies it actually works**: shows latency, exit IP and geo, side by side with your direct
  connection. If the exit IPs differ, traffic really is going through the node.
- Bypasses loopback and LAN ranges by default, so reaching the proxy host itself never loops
- Generates a shell env script so `curl` / `git` / `apt` go through the proxy too

See [中文说明](#中文说明) below for full details, build instructions and FAQ.

---

## 中文说明

### 这是什么

如果你在另一台设备上跑了 Clash / Mihomo / sing-box 之类的代理客户端，想让**当前这台机器**也走那个节点，通常得去系统设置里翻代理配置、手动填 IP 和端口，用完再手动关掉。

ProxyKnob 把这件事变成一个按钮：填一次 IP 和端口，点「开启系统代理」就生效，点「切换回直连」就还原。

**为什么不直接用代理客户端自己的界面？** 因为很多代理客户端跑在另一台机器上（家里的小服务器、路由器、另一台电脑）。这台机器上没有客户端，所以需要一个工具把系统代理指向那个节点。

### 特性

- **一键切换** —— 开启系统代理 / 切回直连，两个按钮
- **跨平台** —— Windows、macOS、Linux，用各系统的原生机制落地
- **三协议** —— HTTP+SOCKS5 混合（Clash/Mihomo 默认）、仅 HTTP、仅 SOCKS5
- **验证是否真的生效** —— 显示延迟、出口 IP、归属地，并与直连结果对比。出口 IP 不同才说明流量真的走了代理
- **智能绕过** —— 默认绕过回环地址与局域网网段，访问内网设备和代理服务器自身不会绕圈
- **终端也能用** —— 自动生成环境变量脚本，让 `curl` / `git` / `apt` 等命令行工具也走代理
- **配置持久化** —— IP、端口、协议、绕过列表自动保存

### 界面截图

**开启代理后** —— 顶部状态变为「代理已开启」，连通性卡片并排给出经代理与直连的延迟、出口 IP 和归属地。
底部一行直接告诉你结论：出口 IP 不同，说明流量确实走了代理节点。

<img src="docs/screenshots/compare.png" alt="开启系统代理后的界面，经代理与直连的连通性结果并排对比" width="820">

**直连状态** —— 代理关闭时界面显示「直连」，代理服务器与协议均为空。

<img src="docs/screenshots/direct.png" alt="直连状态下的界面" width="820">

**终端环境变量** —— 展开「终端 / 命令行」卡片即可查看并复制脚本，让 `curl` / `git` / `apt` 也走代理。

<img src="docs/screenshots/env.png" alt="展开终端环境变量脚本的界面" width="820">

**代理不可达** —— 节点没启动或 IP 填错时，红色横幅与连通性卡片会指出具体失败阶段和原因。

<img src="docs/screenshots/fail.png" alt="代理端口不可达时的错误提示界面" width="820">

> 截图中的数据均为实测：直连出口 `183.241.246.125`（北京），经代理出口 `45.196.237.36`（中国香港）。
> 界面由 `scripts/screenshots/shoot.sh` 用无头 Chrome 渲染真实前端生成，可随时重新生成。

### 快速开始

1. 启动应用
2. 在「代理 IP / 主机名」填入代理节点地址，端口填对应端口
3. 协议选「HTTP + SOCKS5 混合端口」（Clash 的 7897 就是混合端口）
4. 点 **开启系统代理**
5. 界面会显示连通性结果 —— 出口 IP 与直连不同即说明代理已生效
6. 需要恢复时点 **切换回直连**

IP 框支持直接粘贴 `192.168.1.33:7897` 或 `http://192.168.1.33:7897`，会自动拆分。

### 下载安装包

预编译安装包在 **[Releases](../../releases)** 页面，按系统选择：

| 系统 | 文件 | 说明 |
|------|------|------|
| Windows | `...-Windows-amd64-setup.exe` | NSIS 安装程序，可选安装范围 |
| Windows | `...-Windows-amd64-portable.zip` | 免安装，解压即用 |
| macOS | `...-macOS-universal.dmg` | 拖入 Applications 即可，Intel 与 Apple Silicon 通用 |
| macOS | `...-macOS-universal.zip` | 免安装，解压即用 |
| Linux | `...-Linux-amd64.tar.gz` | 面向 Ubuntu 24.04+ / Debian 13+（WebKitGTK 4.1） |
| Linux | `...-Linux-amd64-webkit2gtk-4.0.tar.gz` | 面向 Ubuntu 22.04 / Debian 12 及更早（WebKitGTK 4.0） |

每个 Release 附带 `SHA256SUMS.txt`，可用 `sha256sum -c SHA256SUMS.txt` 校验完整性。

> **Linux 为什么有两个包？** WebKitGTK 4.0 与 4.1 的 ABI 不兼容，
> 4.1 编译产物在旧系统上无法运行，反之亦然。按你的发行版选择即可。

**首次运行的系统提示**

安装包未做代码签名，首次运行可能被系统拦截：

- **macOS**：提示「无法验证开发者」时，右键应用 → **打开**，或执行
  `xattr -cr /Applications/ProxyKnob.app`
- **Windows**：SmartScreen 提示时点 **更多信息** → **仍要运行**
- **Linux**：需要赋予执行权限 `chmod +x ProxyKnob`

### 各平台生效机制

| 平台 | 机制 |
|------|------|
| Windows | 写 `HKCU\...\Internet Settings` 注册表，并调用 `InternetSetOption` 刷新 WinINet，让已运行的程序立即感知 |
| macOS | 调用 `networksetup` 为所有已启用的网络服务设置 Web / SecureWeb / SOCKS 代理 |
| Linux | GNOME 系走 `gsettings`；KDE Plasma 走 `kwriteconfig`；同时写出终端环境变量脚本 |

> 三平台代码均通过 `go vet` 与交叉编译验证（`GOOS=windows` / `GOOS=darwin` / `GOOS=linux`）。
> Linux 版已完成端到端功能验证；Windows 与 macOS 需在各自系统上编译。

### 终端走代理

系统代理只影响浏览器和遵循系统设置的应用。命令行工具需要环境变量：

```bash
source ~/.config/proxyknob/proxy-env.sh
```

界面「终端 / 命令行」卡片里可以查看并复制这段脚本。

### 构建

**前置依赖**

- Go 1.26+（Wails v2.17 要求）
- Node.js 18+
- Wails CLI：`go install github.com/wailsapp/wails/v2/cmd/wails@latest`

**Linux**

```bash
sudo apt install build-essential libgtk-3-dev libwebkit2gtk-4.1-dev
wails build -tags webkit2_41
```

> Ubuntu 24.04+ / Debian 13+ 只提供 `webkit2gtk-4.1`，**必须加 `-tags webkit2_41`**；
> 较老的发行版只有 `webkit2gtk-4.0`，直接 `wails build` 即可。

**Windows**

需要 [WebView2 Runtime](https://developer.microsoft.com/microsoft-edge/webview2/)（Win11 已内置）。

```powershell
wails build
# 产出 build\bin\ProxyKnob.exe
```

**macOS**

```bash
wails build
# 产出 build/bin/ProxyKnob.app
```

**自动构建与发布（GitHub Actions）**

`.github/workflows/release.yml` 会在推送 `v*` 标签时自动构建三平台安装包并发布到 Releases：

```bash
git tag v1.0.0
git push origin v1.0.0
```

流水线包含 3 个任务：

| 任务 | 内容 |
|------|------|
| `build` | Linux（WebKit 4.1）、Windows（含 NSIS 安装包）、macOS（universal + dmg） |
| `build-legacy-linux` | 旧系统用的 WebKit 4.0 包，在 `ubuntu:22.04` 容器内构建；失败不影响发布 |
| `release` | 汇总所有产物、生成 SHA256 校验值、创建 Release |

也可以在 Actions 页面手动触发（`workflow_dispatch`）——只构建并保留 artifacts 7 天，不发布。

> 流水线使用 `secrets.GITHUB_TOKEN` 上传 Release，仓库需开启
> Settings → Actions → General → Workflow permissions 的 **Read and write permissions**。

**没有 root 权限？**

仓库里的 `devenv.sh` 提供了一个免 root 的编译方案：用 `apt-get download` 把依赖拉到本地、
`dpkg -x` 解压到用户目录，再让 pkg-config 指向该前缀。详见脚本开头的注释。

```bash
source ./devenv.sh
wails build -tags webkit2_41
```

### 目录结构

```
proxyknob/
├── main.go                     # Wails 入口
├── app.go                      # 暴露给前端的方法 + 配置持久化
├── internal/proxy/
│   ├── proxy.go                # 公共类型、配置校验、连通性测试
│   ├── proxy_windows.go        # Windows 注册表 + WinINet 刷新
│   ├── proxy_darwin.go         # macOS networksetup
│   ├── proxy_linux.go          # Linux gsettings / kwriteconfig
│   └── envscript_other.go      # 非 Linux 平台的桩函数
├── frontend/
│   ├── src/App.vue              # 界面
│   └── index.html               # 窗口图标以 data URI 内联在此
├── docs/
│   ├── logo/                    # logo 源文件（SVG）与各尺寸 PNG
│   └── screenshots/             # README 用的界面截图
├── scripts/
│   ├── logo/                    # 由 SVG 生成各尺寸图标
│   └── screenshots/             # 截图生成脚本（无头 Chrome + 模拟后端）
├── build/appicon.png            # Wails 应用图标（构建时自动生成 .ico / .icns）
└── devenv.sh                    # 免 root 构建环境（可选）
```

**重新生成截图**

界面改动后可以重新生成 README 里的截图（需要已构建的前端与 Chrome）：

```bash
cd frontend && npm run build && cd ..
./scripts/screenshots/shoot.sh
```

**重新生成图标**

改 `docs/logo/logo.svg` 后重新生成各尺寸 PNG（`build/appicon.png` 会被 Wails 自动转成
Windows `.ico` 与 macOS `.icns`）：

```bash
./scripts/logo/build-icons.sh
```

### Logo

旋钮指向右侧档位——左档空心点代表**直连**，右档实心点代表**代理**，亮起的弧段表示当前选中的范围。

| 文件 | 用途 |
|------|------|
| `docs/logo/logo.svg` | 主 logo（矢量源文件，改这个） |
| `docs/logo/logo-horizontal.svg` | 横版，图标 + 文字 |
| `docs/logo/logo-{512,256,128}.png` | 各尺寸位图 |
| `docs/logo/favicon-32.png` | 小尺寸 |
| `build/appicon.png` | Wails 应用图标 |

主色 `#2F6FED`（与应用界面主色一致），渐变 `#4C8DFF → #2459CF`。

### 常见问题

**开了代理但浏览器没反应？**
- 先点界面里的「测试代理」，确认端口可达
- 浏览器可能缓存了代理设置，重启浏览器试试
- 终端里的工具不读系统代理，需要 `source` 环境变量脚本

**Windows 上关闭代理后其他代理软件的配置丢了？**
不会。关闭时只把 `ProxyEnable` 置 0，保留 `ProxyServer` / `ProxyOverride` 的原值。

**Linux 上提示「未检测到 GNOME / KDE 桌面环境」？**
说明当前是纯窗口管理器（如 i3、dwm），它们没有统一的系统代理机制。请使用界面里的终端环境变量脚本。

**用这个会不会有安全风险？**
ProxyKnob 只修改本机的系统代理设置，不收集任何数据、不后台联网。唯一的外发请求是你主动点的
连通性测试，它会访问 Google / Cloudflare / ipinfo 等公开探测地址来确认代理是否生效。

### 已知限制

- Windows 与 macOS 的可执行文件需要在各自系统上编译，暂未提供预编译包
- 暂不支持代理认证（用户名 / 密码）
- 暂不支持保存多个节点切换（目前只记住最近一次配置）

### 贡献

欢迎提 Issue 和 PR。提交前请确认：

- `go vet ./...` 无告警
- 三平台交叉编译通过：`GOOS=windows go build ./...`、`GOOS=darwin go build ./...`、`GOOS=linux go build ./...`
- 改动系统代理逻辑时，请在对应平台的真实系统上验证过

### License

[MIT](LICENSE)
