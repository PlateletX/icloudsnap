#!/bin/bash
# backup-home-to-icloud.sh
# 把整个 ~ 增量镜像进 iCloud Drive 里的一个加密 sparsebundle。
# 用法:
#   bash backup-home-to-icloud.sh            # 首次建包并同步; 之后再跑就是增量
#   bash backup-home-to-icloud.sh -n         # 演练, 只看会做什么
# 依赖: macOS 自带的 hdiutil / rsync
set -euo pipefail

CLOUD="$HOME/Library/Mobile Documents/com~apple~CloudDocs"
BUNDLE="$CLOUD/HomeBackup.sparsebundle"
VOL="/Volumes/HomeBackup"
DEST="$VOL/Home"

DRY=0
if [ "${1:-}" = "-n" ] || [ "${1:-}" = "--dry-run" ]; then DRY=1; fi

[ -d "$CLOUD" ] || { echo "找不到 iCloud Drive 目录: $CLOUD"; exit 1; }

if [ ! -d "$BUNDLE" ]; then
  if [ "$DRY" = 1 ]; then echo "==> [演练] 将创建加密 sparsebundle: $BUNDLE"; exit 0; fi
  # sparsebundle 的 size 是容量上限（稀疏，写到多少占多少）。~ 快照约 3.5G，10 份增量 100g 足够；可用 hdiutil resize 再扩。
  echo "==> 首次: 创建加密 sparsebundle (会提示设置密码, 密码务必记牢)"
  hdiutil create -type SPARSEBUNDLE -fs APFS -size "${BUNDLE_SIZE:-100g}" -encryption AES-256 \
    -volname HomeBackup "$BUNDLE"
fi

echo "==> 挂载 $BUNDLE"
hdiutil attach -nobrowse -mountpoint "$VOL" "$BUNDLE" >/dev/null
cleanup() { hdiutil detach "$VOL" >/dev/null 2>&1 || true; }
trap cleanup EXIT

# 默认排除: 可重建的缓存 / 回收站 / 自身(防递归) + backup-excludes.txt 里的推荐清单
SCRIPT_DIR="$(cd "$(dirname "${BASH_SOURCE[0]}")" && pwd)"
EXCLUDES=(
  --exclude='Library/Mobile Documents/'
  --exclude='Library/CloudStorage/'
  --exclude='Library/Caches/'
  --exclude='.Trash/'
  --exclude='.cache/'
)
if [ -f "$SCRIPT_DIR/backup-excludes.txt" ]; then
  EXCLUDES+=( "--exclude-from=$SCRIPT_DIR/backup-excludes.txt" )
fi

RSYNC_ARGS=(-a --no-specials --no-devices --stats --delete "${EXCLUDES[@]}")
if [ "$DRY" = 1 ]; then RSYNC_ARGS+=(-n); fi

echo "==> 同步 $HOME/ -> $DEST/"
rsync "${RSYNC_ARGS[@]}" "$HOME/" "$DEST/"

echo "==> 卸载 (之后 iCloud 会自动上传改动块)"
hdiutil detach "$VOL" >/dev/null
trap - EXIT
echo "完成。首次 200GB+ 上传时间较长: 插电、保持联网。"
