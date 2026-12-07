<div align="center">

<img src="docs/logo/logo.svg" alt="ProxyKnob logo" width="128" height="128">

# ProxyKnob

**Turn the knob: route your whole system through a LAN proxy node — or flip back to direct. One click.**
**Cross-platform desktop app built with Wails (Go + Vue 3).**

[![简体中文](https://img.shields.io/badge/简体中文-切换-8A94A6?style=flat-square)](README.md)
[![English](https://img.shields.io/badge/English-current-2F6FED?style=flat-square)](README.en.md)

[![License: MIT](https://img.shields.io/badge/License-MIT-blue.svg)](LICENSE)
[![Platform](https://img.shields.io/badge/platform-Windows%20%7C%20macOS%20%7C%20Linux-lightgrey.svg)](#how-it-works-per-platform)
[![Go](https://img.shields.io/badge/go-1.26%2B-00ADD8.svg)](https://go.dev)
[![Wails](https://img.shields.io/badge/wails-v2-red.svg)](https://wails.io)

<img src="docs/screenshots/compare.png" alt="ProxyKnob with the system proxy enabled: the connectivity card compares latency, exit IP and geo for proxied vs direct side by side" width="820">

</div>

---

## What it is

If you run a proxy client such as Clash / Mihomo / sing-box on another device and want **this**
machine to use that node too, you normally have to dig through OS network settings, type in an
IP and port by hand, and remember to turn it off again afterwards.

ProxyKnob turns that into a button: enter the IP and port once, click **Enable system proxy** to
apply it, click **Switch back to direct** to restore.

**Why not just use the proxy client's own UI?** Many proxy clients run on a different machine
(a home server, a router, another desktop). This machine has no client of its own — so you need
something to point the OS at that node.

## Highlights

- **One-click toggle** — enable the system proxy / switch back to direct, two buttons
- **Cross-platform** — Windows, macOS and Linux, each using its native mechanism
- **Three protocols** — HTTP+SOCKS5 mixed (the Clash/Mihomo default), HTTP only, SOCKS5 only
- **Verifies it actually works** — shows latency, exit IP and geo side by side with your direct
  connection. If the exit IPs differ, traffic really is going through the node
- **Smart bypass** — loopback and LAN ranges are bypassed by default, so reaching the proxy host
  itself never loops
- **Works in the terminal too** — generates an env script so `curl` / `git` / `apt` go through
  the proxy as well
- **Config persisted** — IP, port, protocol and bypass list are saved automatically

## Screenshots

**Proxy enabled** — the status changes to "proxy on", and the connectivity card shows latency,
exit IP and geo for proxied vs direct side by side. The bottom line spells out the conclusion:
different exit IPs mean traffic really is going through the node.

<img src="docs/screenshots/compare.png" alt="System proxy enabled, comparing proxied and direct connectivity results side by side" width="820">

**Direct** — with the proxy off the UI shows "direct", and both proxy server and protocol are empty.

<img src="docs/screenshots/direct.png" alt="The app in direct mode" width="820">

**Terminal environment variables** — expand the "Terminal / CLI" card to view and copy the script
that makes `curl` / `git` / `apt` use the proxy.

<img src="docs/screenshots/env.png" alt="The terminal environment variable script expanded" width="820">

**Proxy unreachable** — if the node isn't running or the IP is wrong, a red banner and the
connectivity card point out the exact failing stage and reason.

<img src="docs/screenshots/fail.png" alt="Error shown when the proxy port is unreachable" width="820">

> Screenshot data is measured, not mocked: direct exit `183.241.246.125` (Beijing), proxied exit
> `45.196.237.36` (Hong Kong, China). The UI is rendered from the real frontend by
> `scripts/screenshots/shoot.sh` using headless Chrome, and can be regenerated at any time.

## Quick start

1. Launch the app
2. Enter the proxy node address in "Proxy IP / host" and the matching port
3. Choose "HTTP + SOCKS5 mixed port" for the protocol (Clash's `7897` is a mixed port)
4. Click **Enable system proxy**
5. The UI shows the connectivity result — an exit IP different from direct means the proxy works
6. Click **Switch back to direct** when you want to restore

The IP field accepts pasted values like `192.168.1.33:7897` or `http://192.168.1.33:7897` and
splits them automatically.

## Download

Prebuilt packages live on the **[Releases](../../releases)** page. Pick the one for your OS:

| OS | File | Notes |
|------|------|------|
| Windows | `...-Windows-amd64-setup.exe` | NSIS installer, install scope selectable |
| Windows | `...-Windows-amd64-portable.zip` | Portable, just unzip and run |
| macOS | `...-macOS-universal.dmg` | Drag into Applications; works on Intel and Apple Silicon |
| macOS | `...-macOS-universal.zip` | Portable, just unzip and run |
| Linux | `...-Linux-amd64.tar.gz` | For Ubuntu 24.04+ / Debian 13+ (WebKitGTK 4.1) |
| Linux | `...-Linux-amd64-webkit2gtk-4.0.tar.gz` | For Ubuntu 22.04 / Debian 12 and older (WebKitGTK 4.0) |

Every release ships a `SHA256SUMS.txt`; verify with `sha256sum -c SHA256SUMS.txt`.

> **Why two Linux packages?** WebKitGTK 4.0 and 4.1 are ABI-incompatible: a binary built against
> 4.1 won't run on older systems, and vice versa. Just pick the one matching your distro.

**First-run system prompts**

The packages are not code-signed, so the OS may block them on first launch:

- **macOS**: on "cannot verify the developer", right-click the app → **Open**, or run
  `xattr -cr /Applications/ProxyKnob.app`
- **Windows**: on the SmartScreen prompt click **More info** → **Run anyway**
- **Linux**: make it executable with `chmod +x ProxyKnob`

## How it works per platform

| Platform | Mechanism |
|------|------|
| Windows | Writes the `HKCU\...\Internet Settings` registry keys and calls `InternetSetOption` to refresh WinINet, so already-running programs pick it up immediately |
| macOS | Calls `networksetup` to set the Web / SecureWeb / SOCKS proxy on every enabled network service |
| Linux | `gsettings` on GNOME, `kwriteconfig` on KDE Plasma; also writes a terminal env script |

> All three backends pass `go vet` and cross-compilation (`GOOS=windows` / `GOOS=darwin` /
> `GOOS=linux`). The Linux build has been verified end to end.

## Proxy in the terminal

The system proxy only affects browsers and apps that honour system settings. Command-line tools
need environment variables:

```bash
source ~/.config/proxyknob/proxy-env.sh
```

You can view and copy this script from the "Terminal / CLI" card in the UI.

## Building

**Prerequisites**

- Go 1.26+ (required by Wails v2.17)
- Node.js 18+
- Wails CLI: `go install github.com/wailsapp/wails/v2/cmd/wails@latest`

**Linux**

```bash
sudo apt install build-essential libgtk-3-dev libwebkit2gtk-4.1-dev
wails build -tags webkit2_41
```

> Ubuntu 24.04+ / Debian 13+ only ship `webkit2gtk-4.1`, so **`-tags webkit2_41` is required**;
> older distros only have `webkit2gtk-4.0`, where plain `wails build` works.

**Windows**

Requires the [WebView2 Runtime](https://developer.microsoft.com/microsoft-edge/webview2/)
(bundled with Windows 11).

```powershell
wails build
# produces build\bin\ProxyKnob.exe
```

**macOS**

```bash
wails build
# produces build/bin/ProxyKnob.app
```

**Automated build and release (GitHub Actions)**

`.github/workflows/release.yml` builds the packages for all three platforms and publishes them to
Releases whenever you push a `v*` tag:

```bash
git tag v1.0.0
git push origin v1.0.0
```

The pipeline has three jobs:

| Job | What it does |
|------|------|
| `build` | Linux (WebKit 4.1), Windows (incl. NSIS installer), macOS (universal + dmg) |
| `build-legacy-linux` | The WebKit 4.0 package for older systems, built inside an `ubuntu:22.04` container; failures don't block the release |
| `release` | Collects all artifacts, generates SHA256 checksums, creates the Release |

You can also trigger it manually from the Actions page (`workflow_dispatch`) — that only builds
and keeps the artifacts for 7 days, without publishing.

> The pipeline uploads the Release with `secrets.GITHUB_TOKEN`, so the repo needs
> Settings → Actions → General → Workflow permissions set to **Read and write permissions**.

**No root access?**

`devenv.sh` provides a root-free build path: it pulls dependencies with `apt-get download`,
extracts them into your user directory with `dpkg -x`, and points pkg-config at that prefix.
See the comments at the top of the script for details.

```bash
source ./devenv.sh
wails build -tags webkit2_41
```

## Project layout

```
proxyknob/
├── main.go                     # Wails entry point
├── app.go                      # Methods exposed to the frontend + config persistence
├── internal/proxy/
│   ├── proxy.go                # Shared types, config validation, connectivity test
│   ├── proxy_windows.go        # Windows registry + WinINet refresh
│   ├── proxy_darwin.go         # macOS networksetup
│   ├── proxy_linux.go          # Linux gsettings / kwriteconfig
│   └── envscript_other.go      # Stub for non-Linux platforms
├── frontend/
│   ├── src/App.vue              # UI
│   └── index.html               # Window icon inlined as a data URI
├── docs/
│   ├── logo/                    # Logo source (SVG) and PNG sizes
│   └── screenshots/             # UI screenshots used in the README
├── scripts/
│   ├── logo/                    # Generates PNG icons from the SVG
│   └── screenshots/             # Screenshot generator (headless Chrome + mock backend)
├── build/appicon.png            # Wails app icon (.ico / .icns generated at build time)
└── devenv.sh                    # Root-free build environment (optional)
```

**Regenerating screenshots**

After changing the UI you can regenerate the README screenshots (needs a built frontend and Chrome):

```bash
cd frontend && npm run build && cd ..
./scripts/screenshots/shoot.sh
```

**Regenerating icons**

After editing `docs/logo/logo.svg`, regenerate the PNG sizes (`build/appicon.png` is turned into
a Windows `.ico` and a macOS `.icns` by Wails automatically):

```bash
./scripts/logo/build-icons.sh
```

## Logo

The knob points at the right-hand position — the hollow dot on the left means **direct**, the
solid dot on the right means **proxy**, and the lit arc shows the currently selected range.

| File | Purpose |
|------|------|
| `docs/logo/logo.svg` | Main logo (vector source — edit this one) |
| `docs/logo/logo-horizontal.svg` | Horizontal version, icon + wordmark |
| `docs/logo/logo-{512,256,128}.png` | Bitmap sizes |
| `docs/logo/favicon-32.png` | Small size |
| `build/appicon.png` | Wails app icon |

Primary colour `#2F6FED` (matching the app UI), gradient `#4C8DFF → #2459CF`.

## FAQ

**Proxy is on but the browser doesn't react?**
- Click "Test proxy" in the UI first to confirm the port is reachable
- The browser may have cached the proxy settings; try restarting it
- Terminal tools don't read the system proxy — `source` the env script

**Did turning the proxy off wipe another proxy tool's settings on Windows?**
No. Turning it off only sets `ProxyEnable` to 0 and leaves `ProxyServer` / `ProxyOverride` intact.

**Linux says "no GNOME / KDE desktop detected"?**
You're on a bare window manager (i3, dwm, …), which has no unified system-proxy mechanism.
Use the terminal env script from the UI instead.

**Is this a security risk?**
ProxyKnob only changes the local system proxy settings. It collects no data and makes no
background network calls. The only outbound requests are the connectivity tests you trigger
yourself, which hit public probe endpoints such as Google / Cloudflare / ipinfo to confirm the
proxy works.

## Known limitations

- No proxy authentication (username / password) yet
- No multi-node switching yet (only the most recent config is remembered)
- Packages are not code-signed, so first launch shows a system prompt (see [Download](#download))

## Contributing

Issues and PRs are welcome. Before submitting, please make sure:

- `go vet ./...` reports no warnings
- Cross-compilation passes for all three platforms: `GOOS=windows go build ./...`,
  `GOOS=darwin go build ./...`, `GOOS=linux go build ./...`
- If you change the system-proxy logic, verify it on a real system of that platform

## License

[MIT](LICENSE)
