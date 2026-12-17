#!/bin/bash
# backup-mac-snapshots-to-icloud.sh
# 整机（数据卷）时间点快照 -> iCloud Drive 的 HomeBackup.sparsebundle
# 用法: sudo bash backup-mac-snapshots-to-icloud.sh [full|lean]
#   full (默认): 除系统伪目录外全要, 约 460GiB
#   lean:        沿用 backup-excludes.txt 的排除（映射到 Users/plateletx/）, 约 96GiB
# 与 backup-home-snapshots-to-icloud.sh 共用同一个稀疏包；快照在 MachineSnapshots/ 下。
set -euo pipefail

[ "$(id -u)" = 0 ] || { echo "请用 sudo 运行: sudo bash $0 [full|lean]"; exit 1; }

WHO="${SUDO_USER:-$USER}"
USER_HOME="$(dscl . -read "/Users/$WHO" NFSHomeDirectory | awk '{print $2}')"
BUNDLE="$USER_HOME/Library/Mobile Documents/com~apple~CloudDocs/HomeBackup.sparsebundle"
VOL="/Volumes/HomeBackup"
SNAPS="$VOL/MachineSnapshots"
KEEP="${KEEP:-10}"
MODE="${1:-full}"
SCRIPT_DIR="$(cd "$(dirname "${BASH_SOURCE[0]}")" && pwd)"

[ -d "$BUNDLE" ] || { echo "请先建包: $BUNDLE（首页脚本 hdiutil create 那条）"; exit 1; }

hdiutil attach -nobrowse -mountpoint "$VOL" "$BUNDLE" >/dev/null
cleanup() { hdiutil detach "$VOL" >/dev/null 2>&1 || true; }
trap cleanup EXIT

mkdir -p "$SNAPS"
STAMP="$(date +%Y%m%d-%H%M%S)"
NEW="$SNAPS/$STAMP"
PREV="$(ls -1dt "$SNAPS"/20*/ 2>/dev/null | head -1 || true)"

EXCLUDES=( --exclude-from="$SCRIPT_DIR/backup-excludes-mac.txt" )
if [ "$MODE" = "lean" ]; then
  EXCLUDES+=( --exclude-from="$SCRIPT_DIR/backup-excludes-mac-lean.txt" )
fi

if [ -n "$PREV" ] && [ -d "$PREV" ]; then
  echo "==> 上一份快照: $PREV"
  rsync -a --no-specials --no-devices --stats --delete "--link-dest=${PREV%/}" "${EXCLUDES[@]}" / "$NEW/"
else
  echo "==> 首份整机快照"
  rsync -a --no-specials --no-devices --stats --delete "${EXCLUDES[@]}" / "$NEW/"
fi

ln -sfn "$STAMP" "$SNAPS/latest"
echo "==> 新快照: $NEW"

n=0
for d in $(ls -1dt "$SNAPS"/20*/ 2>/dev/null); do
  n=$((n+1))
  if [ "$n" -gt "$KEEP" ]; then echo "==> 删除旧快照 $d"; rm -rf -- "$d"; fi
done

echo "==> 卸载（iCloud 只上传改动块）"
hdiutil detach "$VOL" >/dev/null
trap - EXIT
echo "完成。$SNAPS 下现有 $n 份快照（保留最近 $KEEP 份）。模式: $MODE"
