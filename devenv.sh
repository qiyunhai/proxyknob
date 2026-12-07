#!/usr/bin/env bash
# 免 root 的 Wails 编译环境（可选）。
#
# 用法：
#   source ./devenv.sh && wails build -tags webkit2_41
#
# 什么时候需要它？
#   你在一台没有 sudo / root 权限的 Debian 系主机上编译，
#   无法 `apt install libgtk-3-dev libwebkit2gtk-4.1-dev`。
#   有 root 权限的话直接装依赖就行，不需要这个脚本。
#
# 原理：
#   1. 用 `apt-get download` 把依赖包拉到本地（这一步不需要 root）
#   2. 用 `dpkg -x` 解压到本地前缀目录
#   3. 用 PKG_CONFIG_SYSROOT_DIR 让 pkg-config 把 /usr/... 重写到本地前缀
#   系统自带的 glibc 头文件与运行库保持不动，避免 ABI 混用。
#
# 依赖准备（首次使用，替换为你系统上实际需要的包名）：
#   sudo -n true 2>/dev/null || true   # 仅用于确认是否有 root
#   apt-get install --print-uris -y --no-install-recommends \
#     libgtk-3-dev libwebkit2gtk-4.1-dev build-essential \
#     | grep -E "^'" | awk '{print $1}' | tr -d "'" > urls.txt
#   mkdir -p "$DEPS_ROOT/../debs" && cd "$DEPS_ROOT/../debs"
#   while read -r u; do curl -sSL -O "$u"; done < ../../urls.txt
#   for f in *.deb; do dpkg -x "$f" "$DEPS_ROOT"; done
#
# 可用环境变量覆盖默认值：
#   PROXYKNOB_DEPS_ROOT   依赖前缀目录（默认 ~/wailsdeps/root）
#   PROXYKNOB_GOROOT      Go 安装目录（默认 ~/sdk/go，仅在存在时使用）

set -o pipefail

DEPS_ROOT="${PROXYKNOB_DEPS_ROOT:-$HOME/wailsdeps/root}"

# ---------------------------------------------------------------------------
# Go
# ---------------------------------------------------------------------------
# 只有在指定的 GOROOT 存在时才接管；否则用系统 PATH 里的 go，
# 这样不会把别人机器上正常安装的 Go 覆盖掉。
if [ -n "$PROXYKNOB_GOROOT" ]; then
  GOROOT_CANDIDATE="$PROXYKNOB_GOROOT"
else
  GOROOT_CANDIDATE="$HOME/sdk/go"
fi
if [ -x "$GOROOT_CANDIDATE/bin/go" ]; then
  export GOROOT="$GOROOT_CANDIDATE"
  export PATH="$GOROOT/bin:$PATH"
fi
[ -d "$HOME/go/bin" ] && export PATH="$HOME/go/bin:$PATH"

# ---------------------------------------------------------------------------
# 本地依赖前缀
# ---------------------------------------------------------------------------
if [ ! -d "$DEPS_ROOT/usr/lib/x86_64-linux-gnu/pkgconfig" ]; then
  echo "[devenv] 未找到本地依赖前缀：$DEPS_ROOT" >&2
  echo "[devenv] 这个脚本只在无法 apt install 的环境下才需要。" >&2
  echo "[devenv] 有 root 权限请直接：" >&2
  echo "[devenv]   sudo apt install build-essential libgtk-3-dev libwebkit2gtk-4.1-dev" >&2
  echo "[devenv] 然后直接 wails build -tags webkit2_41" >&2
  return 1 2>/dev/null || exit 1
fi

export PATH="$DEPS_ROOT/usr/bin:$PATH"

# gcc 的版本目录因发行版而异（14 / 15 / 16 ...），这里动态探测，不写死。
GCC_VER=""
for d in "$DEPS_ROOT"/usr/lib/gcc/x86_64-linux-gnu/*/; do
  [ -d "$d" ] && GCC_VER="$(basename "$d")"
done

# 不设置 GCC_EXEC_PREFIX：cc1 常由系统已装的 cpp-N 提供，
# 强行把查找路径指向本地前缀反而会找不到。用 COMPILER_PATH 追加即可。
COMPILER_PATH="$DEPS_ROOT/usr/lib/x86_64-linux-gnu:$DEPS_ROOT/usr/bin"
LIBRARY_PATH="$DEPS_ROOT/usr/lib/x86_64-linux-gnu"
[ -n "$GCC_VER" ] && {
  COMPILER_PATH="$DEPS_ROOT/usr/libexec/gcc/x86_64-linux-gnu/$GCC_VER:$DEPS_ROOT/usr/lib/gcc/x86_64-linux-gnu/$GCC_VER:$COMPILER_PATH"
  LIBRARY_PATH="$LIBRARY_PATH:$DEPS_ROOT/usr/lib/gcc/x86_64-linux-gnu/$GCC_VER"
}
export COMPILER_PATH LIBRARY_PATH

# 只查本地前缀里的 .pc，并把它们写的 /usr/... 重写到本地前缀
export PKG_CONFIG_LIBDIR="$DEPS_ROOT/usr/lib/x86_64-linux-gnu/pkgconfig:$DEPS_ROOT/usr/share/pkgconfig"
export PKG_CONFIG_PATH="$PKG_CONFIG_LIBDIR"
export PKG_CONFIG_SYSROOT_DIR="$DEPS_ROOT"

export CGO_ENABLED=1
export GOFLAGS="-mod=mod"
# 国内网络可改为 https://goproxy.cn,direct
export GOPROXY="${GOPROXY:-https://proxy.golang.org,direct}"

# ---------------------------------------------------------------------------
# 修复悬空的 .so 符号链接
# ---------------------------------------------------------------------------
# dev 包里的 .so 是指向运行库的符号链接（如 libgtk-3.so -> libgtk-3.so.0）。
# 运行库通常系统已装、apt 不会再下载，导致本地前缀里的链接悬空、链接阶段报
# "找不到 -lgtk-3"。这里把它们重新指向系统库目录下的真实文件。
SYS_LIB="/usr/lib/x86_64-linux-gnu"
if [ -d "$SYS_LIB" ]; then
  _fixed=0
  for _link in "$DEPS_ROOT"/usr/lib/x86_64-linux-gnu/*.so; do
    [ -L "$_link" ] || continue
    [ -e "$_link" ] && continue
    _target=$(readlink "$_link")
    if [ -e "$SYS_LIB/$_target" ]; then
      ln -sf "$SYS_LIB/$_target" "$_link"
      _fixed=$((_fixed + 1))
    fi
  done
  [ "$_fixed" -gt 0 ] && echo "[devenv] 修复了 $_fixed 个悬空 .so 链接"
fi

# cgo 链接时必须显式给出本地前缀的库目录（.pc 文件里没有写 libdir）
CGO_LDFLAGS="-L$DEPS_ROOT/usr/lib/x86_64-linux-gnu"
[ -n "$GCC_VER" ] && CGO_LDFLAGS="$CGO_LDFLAGS -L$DEPS_ROOT/usr/lib/gcc/x86_64-linux-gnu/$GCC_VER"
export CGO_LDFLAGS

# 运行时：本地前缀里的库若比系统新，优先加载
export LD_LIBRARY_PATH="$DEPS_ROOT/usr/lib/x86_64-linux-gnu:$DEPS_ROOT/usr/lib${LD_LIBRARY_PATH:+:$LD_LIBRARY_PATH}"

echo "[devenv] DEPS_ROOT = $DEPS_ROOT"
echo "[devenv] go        = $(go version 2>&1)"
echo "[devenv] gcc       = $(gcc --version 2>&1 | head -1)"
echo "[devenv] gcc ver   = ${GCC_VER:-未探测到}"
echo "[devenv] pkgconf   = $(pkg-config --version 2>&1)"
echo "[devenv] gtk+-3.0  = $(pkg-config --modversion gtk+-3.0 2>&1)"
echo "[devenv] webkit    = $(pkg-config --modversion webkit2gtk-4.1 2>&1)"
