# icloudsnap — iCloud 时间点快照 CLI

纯 Go 命令行工具，用来替代原来的 bash 包装：自己判断当前网络是否移动热点，不是才做 iCloud
Drive 里 `HomeBackup.sparsebundle` 的 `rsync --link-dest` 时间点快照。

## 构建

    cd /Users/plateletx/Desktop/Projects/icloudsnap && go build -trimpath -ldflags="-s -w" -o icloudsnap .

项目目录：根目录是 Go CLI（main.go / go.mod / README.md / main_test.go）；`backup/` 下是早先的 bash 脚本、排除清单、备份清单与 VST 清单。构建产物不放这里（`.gitignore` 已忽略 `/icloudsnap`）；装到 `~/.local/bin/icloudsnap`（本机 PATH 首位；`/usr/local/bin` 需要 sudo）。

## 命令

    icloudsnap check            看当前网关 / SSID 是否判为移动热点
    icloudsnap run              跑一次快照（热点则跳过，写日志）
    icloudsnap status           看最近日志和已有快照
    icloudsnap install-agent    安装每天 03:30 的 LaunchAgent（~/Library/LaunchAgents/com.plateletx.icloudsnap.plist）
    icloudsnap set-passphrase   把稀疏包密码存进登录钥匙串（run 时 hdiutil -stdinpass 用）
    icloudsnap uninstall-agent  卸载 LaunchAgent

环境变量 `ICLOUDSNAP_KEEP`：保留快照数，默认 10。

## 热点判断

- 默认路由网关落在以下网段 → 判为热点，跳过：
  - 172.20.10.0/28（iPhone 个人热点 / USB 网络共享）
  - 192.168.43.0/24、192.168.42.0/24（Android 热点）
  - 192.168.137.0/24（Windows 热点）
- SSID 含 iphone / android / 热点 → 也跳过（macOS 新版读 SSID 要定位权限，拿不到就不依赖）。
- 不是 Wi-Fi（有线）→ 正常跑。

## 依赖与路径

- 排除清单：`~/.local/share/backup-manifests/backup-excludes.txt`
- 日志：`~/.local/share/backup-logs/icloudsnap.log`
- 快照：`/Volumes/HomeBackup/Snapshots/<YYYYMMDD-HHMMSS>/`，`latest` 指向最新一份
- 需要先有 `~/Library/Mobile Documents/com~apple~CloudDocs/HomeBackup.sparsebundle`
