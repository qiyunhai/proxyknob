#!/usr/bin/env bash
# 把仓库里的 GitHub 用户名占位符替换成真实用户名。
#
# 用法：./scripts/set-github-user.sh <你的 GitHub 用户名>
#
# 替换后记得重新构建一次（go.mod 的 module 路径变了）：
#   source ./devenv.sh && wails build -tags webkit2_41

set -euo pipefail

if [ $# -lt 1 ] || [ -z "${1:-}" ]; then
  echo "用法: $0 <你的 GitHub 用户名>" >&2
  exit 1
fi

NAME="$1"
ROOT="$(cd "$(dirname "$0")/.." && pwd)"
cd "$ROOT"

FILES=("go.mod" "app.go" "wails.json" "LICENSE")
CHANGED=0

for f in "${FILES[@]}"; do
  [ -f "$f" ] || continue
  if grep -q "YOUR_GITHUB_USERNAME" "$f"; then
    sed -i.bak "s/YOUR_GITHUB_USERNAME/${NAME}/g" "$f"
    rm -f "$f.bak"
    echo "已更新 $f"
    CHANGED=$((CHANGED + 1))
  fi
done

if [ "$CHANGED" -eq 0 ]; then
  echo "没有找到占位符，可能已经替换过了。"
else
  echo
  echo "共更新 $CHANGED 个文件。请重新构建并提交："
  echo "  source ./devenv.sh && wails build -tags webkit2_41"
  echo "  git commit -am \"chore: set GitHub username to ${NAME}\""
fi
