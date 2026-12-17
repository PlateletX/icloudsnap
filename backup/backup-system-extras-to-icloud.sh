#!/bin/bash
# backup-system-extras-to-icloud.sh
# 把 ~ 之外值得留的系统级目录，补进同一个 HomeBackup.sparsebundle。
# 先跑过 backup-home-to-icloud.sh（已有 HomeBackup.sparsebundle），再用 sudo 跑本脚本。
set -euo pipefail

CLOUD="$HOME/Library/Mobile Documents/com~apple~CloudDocs"
BUNDLE="$CLOUD/HomeBackup.sparsebundle"
VOL="/Volumes/HomeBackup"
DEST="$VOL/SystemSide"

[ -d "$BUNDLE" ] || { echo "请先运行 backup-home-to-icloud.sh 创建 $BUNDLE"; exit 1; }

hdiutil attach -nobrowse -mountpoint "$VOL" "$BUNDLE" >/dev/null
cleanup() { hdiutil detach "$VOL" >/dev/null 2>&1 || true; }
trap cleanup EXIT

DIRS=(
  "/Library/Audio"                # 3.4G: 音频插件 VST/VST3/AU
  "/Library/Application Support"  # 19G: 厂商数据 / 音色库 / 授权
  "/Library/Preferences"          # 14M: 系统级偏好 + SystemConfiguration
  "/Library/Keychains"            # 3.4M
  "/Library/LaunchDaemons"        # 36K: 自装后台服务
  "/Library/LaunchAgents"
  "/Library/Scripts"
  "/Library/ColorSync"
  "/Library/User Template"
  "/private/etc"                  # 1.5M: hosts 等系统配置
  "/Users/Shared"                 # 56K
)

for d in "${DIRS[@]}"; do
  echo "==> $d"
  sudo mkdir -p "$DEST$d"
  sudo rsync -a --no-specials --no-devices --stats "$d/" "$DEST$d/"
done

echo "==> 卸载"
hdiutil detach "$VOL" >/dev/null
trap - EXIT
echo "完成。"
