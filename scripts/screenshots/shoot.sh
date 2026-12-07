#!/usr/bin/env bash
# 生成 README 用的界面截图。
#
# 做法：把真实的前端构建产物（frontend/dist）拿过来，注入一份模拟后端
# （mock-backend.js，数据取自本机实测），用无头 Chrome 渲染并截图。
# 这样截出来的是真实界面与真实样式，只是后端调用被替换成固定数据。
#
# 用法：
#   ./scripts/screenshots/shoot.sh            # 生成全部场景
#   ./scripts/screenshots/shoot.sh enabled    # 只生成指定场景
#
# 依赖：google-chrome（或 chromium）、python3、已构建的 frontend/dist

set -euo pipefail

ROOT="$(cd "$(dirname "$0")/../.." && pwd)"
DIST="$ROOT/frontend/dist"
OUT="$ROOT/docs/screenshots"
WORK="$(mktemp -d)"
PORT="${SHOT_PORT:-8765}"
W="${SHOT_W:-920}"
H="${SHOT_H:-1080}"
SCALE="${SHOT_SCALE:-2}"

ALL_SCENES=(direct enabled compare env fail)

if [ $# -gt 0 ]; then
  SCENES=("$@")
else
  SCENES=("${ALL_SCENES[@]}")
fi

# ---- 依赖检查 ----
if [ ! -d "$DIST" ]; then
  echo "错误：找不到 $DIST，请先构建前端：cd frontend && npm run build" >&2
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

mkdir -p "$OUT"

# ---- 组装临时站点 ----
cp -r "$DIST/." "$WORK/"
cp "$ROOT/scripts/screenshots/mock-backend.js" "$WORK/mock-backend.js"
cp "$ROOT/scripts/screenshots/driver.js" "$WORK/driver.js"

# 在模块脚本之前注入两个普通脚本（module 脚本是 defer 的，普通脚本会先执行）
python3 - "$WORK/index.html" <<'PY'
import sys, re, pathlib
p = pathlib.Path(sys.argv[1])
html = p.read_text(encoding='utf-8')
inject = (
    '    <script src="/mock-backend.js"></script>\n'
    '    <script src="/driver.js"></script>\n'
)
# 插到第一个 <script type="module" 之前
m = re.search(r'[ \t]*<script type="module"', html)
if not m:
    raise SystemExit('未找到 module script，无法注入')
html = html[:m.start()] + inject + html[m.start():]
p.write_text(html, encoding='utf-8')
print('已注入模拟后端与驱动脚本')
PY

# ---- 起本地静态服务 ----
cleanup() {
  if [ -n "${SRV_PID:-}" ]; then kill "$SRV_PID" 2>/dev/null || true; fi
  rm -rf "$WORK"
}
trap cleanup EXIT

python3 -m http.server "$PORT" --directory "$WORK" >/dev/null 2>&1 &
SRV_PID=$!

# 等服务就绪
for _ in $(seq 1 40); do
  if curl -fsS -o /dev/null "http://127.0.0.1:$PORT/index.html" 2>/dev/null; then break; fi
  sleep 0.25
done

# ---- 逐场景截图 ----
# 两遍法：第一遍量出内容实际高度，第二遍按该高度精确截图，避免底部留白。
#
# 无头 Chrome 的窗口高度比视口高度多出一截（浏览器自身 UI），所以要用
# 「内容高度 + (窗口高度 - 视口高度)」作为第二遍的窗口高度。
MEASURE_WIN_H=2400

measure() {
  local scene="$1"
  "$CHROME" \
    --headless=new \
    --no-sandbox \
    --disable-gpu \
    --window-size="$W,$MEASURE_WIN_H" \
    --virtual-time-budget=6000 \
    --dump-dom \
    "http://127.0.0.1:$PORT/index.html?scene=$scene" 2>/dev/null \
    | grep -oE 'data-(content|viewport)-height="[0-9]*"'
}

for scene in "${SCENES[@]}"; do
  out="$OUT/$scene.png"
  rm -f "$out"

  probe="$(measure "$scene" || true)"
  content_h="$(printf '%s' "$probe" | grep -oE 'data-content-height="[0-9]*"' | grep -oE '[0-9]+' || true)"
  vh="$(printf '%s' "$probe" | grep -oE 'data-viewport-height="[0-9]*"' | grep -oE '[0-9]+' || true)"

  if [ -z "$content_h" ] || [ -z "$vh" ]; then
    echo "→ $scene  （量高失败，退回默认高度 $H）"
    h="$H"
  else
    # 窗口高度 = 内容高度 + 窗口与视口的差值
    h=$(( content_h + MEASURE_WIN_H - vh ))
    echo "→ $scene  （内容 ${content_h}px → 窗口 ${h}px）"
  fi

  "$CHROME" \
    --headless=new \
    --no-sandbox \
    --disable-gpu \
    --hide-scrollbars \
    --force-device-scale-factor="$SCALE" \
    --window-size="$W,$h" \
    --virtual-time-budget=6000 \
    --screenshot="$out" \
    "http://127.0.0.1:$PORT/index.html?scene=$scene" >/dev/null 2>&1 || true

  if [ ! -s "$out" ]; then
    echo "  ✗ 截图失败" >&2
    continue
  fi

  # 裁掉底部空白：截图高度是窗口高度，比内容多出 (窗口 - 视口) 的差值。
  # 内容高度按 device scale factor 换算成物理像素。
  if [ -n "$content_h" ]; then
    python3 "$ROOT/scripts/screenshots/crop_png.py" \
      "$out" "$out.tmp.png" $(( content_h * SCALE )) >/dev/null 2>&1 \
      && mv "$out.tmp.png" "$out" \
      || { rm -f "$out.tmp.png"; echo "  （裁剪跳过，保留原图）"; }
  fi

  echo "  ✓ $(du -h "$out" | cut -f1)  $out"
done

echo
echo "完成，输出目录：$OUT"
