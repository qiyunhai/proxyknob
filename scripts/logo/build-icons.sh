#!/usr/bin/env bash
# 由 docs/logo/logo.svg 生成各尺寸 PNG 图标。
#
# 产出：
#   build/appicon.png          512x512，Wails 用它自动生成 Windows .ico 与 macOS .icns
#   docs/logo/logo-512.png     文档用
#   docs/logo/logo-256.png
#   docs/logo/logo-128.png
#   docs/logo/favicon-32.png
#
# 用法：./scripts/logo/build-icons.sh
# 依赖：google-chrome（或 chromium）、python3

set -euo pipefail

ROOT="$(cd "$(dirname "$0")/../.." && pwd)"
SRC="$ROOT/docs/logo/logo.svg"
OUT_DOC="$ROOT/docs/logo"
OUT_BUILD="$ROOT/build"
WORK="$(mktemp -d)"
PORT="${LOGO_PORT:-8771}"

if [ ! -f "$SRC" ]; then
  echo "错误：找不到 $SRC" >&2
  exit 1
fi

CHROME=""
for c in google-chrome chromium chromium-browser; do
  if command -v "$c" >/dev/null 2>&1; then CHROME="$c"; break; fi
done
if [ -z "$CHROME" ]; then
  echo "错误：找不到 Chrome / Chromium" >&2
  exit 1
fi

mkdir -p "$OUT_DOC" "$OUT_BUILD"
cp "$SRC" "$WORK/logo.svg"

# 页面：SVG 固定为目标尺寸并居中于透明画布。
#
# 注意：不能把 SVG 设成 100vw/100vh —— 无头 Chrome 的视口高度比窗口高度小一截
# （浏览器 UI），按视口铺满会让 SVG 渲染高度不足，裁剪后底部被切掉一截。
# 这里让 SVG 用绝对像素尺寸，窗口给足余量，SVG 之外全是透明背景。
cat > "$WORK/index.html" <<'HTML'
<!DOCTYPE html>
<html>
<head>
<meta charset="utf-8">
<style>
  html, body { margin: 0; padding: 0; background: transparent; }
  body { display: flex; justify-content: center; align-items: flex-start; }
  img { display: block; flex: none; }
</style>
</head>
<body><img id="logo" src="logo.svg" alt=""></body>
<script>
  // 按 URL 的 ?size= 设置 SVG 的绝对像素尺寸
  var size = parseInt(new URLSearchParams(location.search).get('size') || '512', 10);
  var img = document.getElementById('logo');
  img.width = size;
  img.height = size;
</script>
</html>
HTML

cleanup() {
  if [ -n "${SRV_PID:-}" ]; then kill "$SRV_PID" 2>/dev/null || true; fi
  rm -rf "$WORK"
}
trap cleanup EXIT

python3 -m http.server "$PORT" --directory "$WORK" >/dev/null 2>&1 &
SRV_PID=$!
for _ in $(seq 1 40); do
  if curl -fsS -o /dev/null "http://127.0.0.1:$PORT/index.html" 2>/dev/null; then break; fi
  sleep 0.25
done

# 渲染一个尺寸的 PNG。
# 窗口给足高度（size + 200），SVG 固定 size 像素贴在左上角，
# 因此截图左上角 size×size 区域正好是完整图标，裁剪时保留这一区域即可。
render() {
  local size="$1" out="$2"
  local win_h=$(( size + 200 ))
  local tmp="$WORK/tmp-$size.png"

  "$CHROME" \
    --headless=new \
    --no-sandbox \
    --disable-gpu \
    --hide-scrollbars \
    --default-background-color=00000000 \
    --window-size="$size,$win_h" \
    --virtual-time-budget=4000 \
    --screenshot="$tmp" \
    "http://127.0.0.1:$PORT/index.html?size=$size" >/dev/null 2>&1 || true

  if [ ! -s "$tmp" ]; then
    echo "  ✗ ${size}px 渲染失败" >&2
    return 1
  fi

  python3 "$ROOT/scripts/logo/crop_png.py" "$tmp" "$out" "$size" >/dev/null 2>&1 \
    || { cp "$tmp" "$out"; }
  rm -f "$tmp"
  echo "  ✓ ${size}x${size}  $out"
}

echo "生成图标："
render 512 "$OUT_BUILD/appicon.png"
render 512 "$OUT_DOC/logo-512.png"
render 256 "$OUT_DOC/logo-256.png"
render 128 "$OUT_DOC/logo-128.png"
render 32  "$OUT_DOC/favicon-32.png"

echo
echo "完成。Wails 会在构建时用 build/appicon.png 自动生成 .ico / .icns。"
