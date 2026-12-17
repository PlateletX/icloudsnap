#!/bin/bash
# backup-home-snapshots-to-icloud.sh
# Time Machine 式的版本快照：每次运行，在 iCloud Drive 的 HomeBackup.sparsebundle 里
# 留一份按时间的快照。用 rsync --link-dest 硬链接未改动文件，所以几乎只占一份的空间。
# 用法: bash backup-home-snapshots-to-icloud.sh            (先跑过 backup-home-to-icloud.sh 建好包)
#       KEEP=10 bash backup-home-snapshots-to-icloud.sh     (保留份数，默认 10)
set -euo pipefail

CLOUD="$HOME/Library/Mobile Documents/com~apple~CloudDocs"
BUNDLE="$CLOUD/HomeBackup.sparsebundle"
VOL="/Volumes/HomeBackup"
SNAPS="$VOL/Snapshots"
KEEP="${KEEP:-10}"
SCRIPT_DIR="$(cd "$(dirname "${BASH_SOURCE[0]}")" && pwd)"
EXCLUDE_FILE="$SCRIPT_DIR/backup-excludes.txt"

[ -d "$BUNDLE" ] || { echo "请先运行 backup-home-to-icloud.sh 创建 $BUNDLE"; exit 1; }

hdiutil attach -nobrowse -mountpoint "$VOL" "$BUNDLE" >/dev/null
cleanup() { hdiutil detach "$VOL" >/dev/null 2>&1 || true; }
trap cleanup EXIT

mkdir -p "$SNAPS"
STAMP="$(date +%Y%m%d-%H%M%S)"
NEW="$SNAPS/$STAMP"
PREV="$(ls -1dt "$SNAPS"/20*/ 2>/dev/null | head -1 || true)"

if [ -n "$PREV" ] && [ -d "$PREV" ]; then
  echo "==> 上一份快照: $PREV"
  rsync -a --no-specials --no-devices --stats --delete "--link-dest=${PREV%/}" \
    --exclude-from="$EXCLUDE_FILE" "$HOME/" "$NEW/"
else
  echo "==> 首份快照"
  rsync -a --no-specials --no-devices --stats --delete --exclude-from="$EXCLUDE_FILE" "$HOME/" "$NEW/"
fi

ln -sfn "$STAMP" "$SNAPS/latest"
echo "==> 新快照: $NEW"

# 只保留最近 KEEP 份
n=0
for d in $(ls -1dt "$SNAPS"/20*/ 2>/dev/null); do
  n=$((n+1))
  if [ "$n" -gt "$KEEP" ]; then echo "==> 删除旧快照 $d"; rm -rf -- "$d"; fi
done

echo "==> 卸载（iCloud 只上传改动块）"
hdiutil detach "$VOL" >/dev/null
trap - EXIT
echo "完成。$SNAPS 下现有 $n 份快照（保留最近 $KEEP 份）。"
