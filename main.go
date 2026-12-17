package main

import (
	"bufio"
	"bytes"
	"fmt"
	"html"
	"net"
	"os"
	"os/exec"
	"path/filepath"
	"sort"
	"strconv"
	"strings"
	"syscall"
	"time"
)

const label = "com.plateletx.icloudsnap"
const keychainService = "com.plateletx.icloudsnap.passphrase"

func homeDir() string {
	h, err := os.UserHomeDir()
	if err != nil || h == "" {
		h = os.Getenv("HOME")
	}
	return h
}

func bundlePath() string {
	return filepath.Join(homeDir(), "Library", "Mobile Documents", "com~apple~CloudDocs", "HomeBackup.sparsebundle")
}
func mountPoint() string   { return "/Volumes/HomeBackup" }
func snapshotsDir() string { return filepath.Join(mountPoint(), "Snapshots") }
func manifestsDir() string {
	return filepath.Join(homeDir(), ".local", "share", "backup-manifests")
}
func excludeFile() string {
	return filepath.Join(manifestsDir(), "backup-excludes.txt")
}
func logFile() string {
	return filepath.Join(homeDir(), ".local", "share", "backup-logs", "icloudsnap.log")
}

func logLine(msg string) {
	_ = os.MkdirAll(filepath.Dir(logFile()), 0755)
	f, err := os.OpenFile(logFile(), os.O_APPEND|os.O_CREATE|os.O_WRONLY, 0644)
	if err != nil {
		return
	}
	defer f.Close()
	fmt.Fprintf(f, "%s %s\n", time.Now().Format("2006-01-02 15:04:05"), msg)
}

func defaultRoute() (gateway, iface string) {
	out, _ := exec.Command("route", "-n", "get", "default").Output()
	sc := bufio.NewScanner(bytes.NewReader(out))
	for sc.Scan() {
		f := strings.Fields(sc.Text())
		if len(f) >= 2 {
			if f[0] == "gateway:" {
				gateway = f[1]
			}
			if f[0] == "interface:" {
				iface = f[1]
			}
		}
	}
	return
}

// iPhone 个人热点是 172.20.10.0/28（网关 172.20.10.1）；
// Android / Windows 热点常见的几段也一并算上。
var hotspotCIDRs = []string{
	"172.20.10.0/28",
	"192.168.43.0/24",
	"192.168.42.0/24",
	"192.168.137.0/24",
}

func isHotspotGateway(gw string) (bool, string) {
	ip := net.ParseIP(gw)
	if ip == nil {
		return false, ""
	}
	for _, c := range hotspotCIDRs {
		_, n, err := net.ParseCIDR(c)
		if err == nil && n.Contains(ip) {
			return true, fmt.Sprintf("gateway %s in %s", gw, c)
		}
	}
	return false, ""
}

func currentSSID() string {
	out, _ := exec.Command("networksetup", "-getairportnetwork", "en0").Output()
	s := strings.TrimSpace(string(out))
	if i := strings.Index(s, ": "); i >= 0 {
		v := strings.TrimSpace(s[i+2:])
		if !strings.HasPrefix(v, "You are not") && !strings.HasPrefix(v, "<redacted>") {
			return v
		}
	}
	return ""
}

func detectHotspot() (bool, string) {
	gw, _ := defaultRoute()
	if hot, why := isHotspotGateway(gw); hot {
		return true, why
	}
	ssid := strings.ToLower(currentSSID())
	for _, k := range []string{"iphone", "android", "热点", "手机共享"} {
		if ssid != "" && strings.Contains(ssid, k) {
			return true, "ssid contains " + k
		}
	}
	return false, ""
}

func listSnapshotDirs() []string {
	es, err := os.ReadDir(snapshotsDir())
	if err != nil {
		return nil
	}
	var out []string
	for _, e := range es {
		if e.IsDir() && strings.HasPrefix(e.Name(), "20") {
			out = append(out, e.Name())
		}
	}
	sort.Sort(sort.Reverse(sort.StringSlice(out)))
	return out
}

func keepCount() int {
	if v := os.Getenv("ICLOUDSNAP_KEEP"); v != "" {
		if n, err := strconv.Atoi(v); err == nil && n > 0 {
			return n
		}
	}
	return 10
}

func cmdCheck() int {
	gw, iface := defaultRoute()
	hot, why := detectHotspot()
	fmt.Printf("interface=%s gateway=%s\n", iface, gw)
	fmt.Printf("hotspot=%v %s\n", hot, why)
	fmt.Printf("ssid=%q\n", currentSSID())
	return 0
}

func getPassphrase() string {
	out, err := exec.Command("security", "find-generic-password", "-w", "-s", keychainService).Output()
	if err != nil {
		return ""
	}
	return strings.TrimRight(string(out), "\r\n")
}

func cmdSetPassphrase() int {
	fmt.Print("HomeBackup.sparsebundle 的密码（不回显）: ")
	_ = exec.Command("stty", "-echo").Run()
	r := bufio.NewReader(os.Stdin)
	pw, _ := r.ReadString('\n')
	_ = exec.Command("stty", "echo").Run()
	fmt.Println()
	pw = strings.TrimRight(pw, "\r\n")
	if pw == "" {
		fmt.Println("空密码，取消")
		return 1
	}
	out, err := exec.Command("security", "add-generic-password", "-U", "-a", os.Getenv("USER"), "-s", keychainService, "-w", pw).CombinedOutput()
	if err != nil {
		fmt.Println("security add-generic-password:", err, strings.TrimSpace(string(out)))
		return 1
	}
	fmt.Println("已存入登录钥匙串（service:", keychainService, "）")
	return 0
}

func refreshLists() {
	md := manifestsDir()
	brew := "/opt/homebrew/bin/brew"
	if _, err := os.Stat(brew); err != nil {
		brew = "brew"
	}
	c := exec.Command(brew, "list")
	c.Env = append(os.Environ(), "PATH=/opt/homebrew/bin:/usr/bin:/bin:/usr/sbin:/sbin")
	if out, err := c.Output(); err != nil {
		logLine("WARN refresh homebrew-list: " + err.Error())
	} else if err := os.WriteFile(filepath.Join(md, "homebrew-list.txt"), out, 0644); err != nil {
		logLine("WARN write homebrew-list: " + err.Error())
	}
	for _, s := range []string{"make-applications-list.py", "make-vst-plugin-list.py"} {
		cmd := exec.Command("/usr/bin/python3", filepath.Join(md, s))
		cmd.Dir = md
		if out, err := cmd.CombinedOutput(); err != nil {
			logLine("WARN refresh " + s + ": " + strings.ReplaceAll(strings.TrimSpace(string(out)), "\n", " | "))
		}
	}
}

func cmdRefreshLists() int {
	refreshLists()
	fmt.Println("lists refreshed")
	return 0
}

func cmdRun() int {
	start := time.Now()
	// launchd 默认 maxfiles 256，rsync 会撞 "Too many open files"：把软限提到硬限
	var rl syscall.Rlimit
	if err := syscall.Getrlimit(syscall.RLIMIT_NOFILE, &rl); err == nil && rl.Cur < rl.Max {
		rl.Cur = rl.Max
		_ = syscall.Setrlimit(syscall.RLIMIT_NOFILE, &rl)
	}
	if hot, why := detectHotspot(); hot {
		msg := "SKIP hotspot: " + why
		logLine(msg)
		fmt.Println(msg)
		return 0
	}
	if _, err := os.Stat(bundlePath()); err != nil {
		msg := "ERROR bundle not found: " + bundlePath()
		logLine(msg)
		fmt.Println(msg)
		return 1
	}
	refreshLists()
	fmt.Println("attaching", bundlePath())
	pw := getPassphrase()
	if pw == "" {
		logLine("WARN no keychain passphrase; run: icloudsnap set-passphrase (interactive prompt may appear)")
	}
	attachArgs := []string{"attach", "-nobrowse", "-mountpoint", mountPoint()}
	if pw != "" {
		attachArgs = append(attachArgs, "-stdinpass")
	}
	attachArgs = append(attachArgs, bundlePath())
	attachCmd := exec.Command("hdiutil", attachArgs...)
	if pw != "" {
		attachCmd.Stdin = strings.NewReader(pw + "\x00")
	}
	if out, err := attachCmd.CombinedOutput(); err != nil {
		msg := "ERROR hdiutil attach: " + strings.TrimSpace(string(out))
		logLine(msg)
		fmt.Println(msg)
		return 1
	}
	attached := true
	detach := func() {
		if attached {
			_, _ = exec.Command("hdiutil", "detach", mountPoint()).CombinedOutput()
			attached = false
		}
	}
	defer detach()

	ds := listSnapshotDirs()
	prev := ""
	if len(ds) > 0 {
		prev = filepath.Join(snapshotsDir(), ds[0])
	}
	stamp := time.Now().Format("20060102-150405")
	newdir := filepath.Join(snapshotsDir(), stamp)
	if err := os.MkdirAll(newdir, 0755); err != nil {
		logLine("ERROR mkdir: " + err.Error())
		fmt.Println(err)
		return 1
	}
	args := []string{"-a", "--no-specials", "--no-devices", "--stats", "--delete"}
	if prev != "" {
		args = append(args, "--link-dest="+prev)
	}
	args = append(args, "--exclude-from="+excludeFile(), homeDir()+"/", newdir+"/")
	out, err := exec.Command("rsync", args...).CombinedOutput()
	if err != nil {
		msg := strings.ReplaceAll(strings.TrimSpace(string(out)), "\n", " | ")
		if len(msg) > 500 {
			msg = msg[:500]
		}
		logLine("FAIL rsync: " + msg)
		fmt.Println(string(out))
		return 1
	}
	latest := filepath.Join(snapshotsDir(), "latest")
	_ = os.Remove(latest)
	_ = os.Symlink(stamp, latest)

	keep := keepCount()
	ds2 := listSnapshotDirs()
	for i := keep; i < len(ds2); i++ {
		_ = os.RemoveAll(filepath.Join(snapshotsDir(), ds2[i]))
		logLine("prune " + ds2[i])
	}
	out, err = exec.Command("hdiutil", "detach", mountPoint()).CombinedOutput()
	attached = false
	if err != nil {
		logLine("WARN detach: " + strings.TrimSpace(string(out)))
	}
	msg := fmt.Sprintf("OK snapshot %s duration %s", stamp, time.Since(start).Round(time.Millisecond))
	logLine(msg)
	fmt.Println(msg)
	return 0
}

func cmdStatus() int {
	fmt.Printf("bundle: %s (exists=%v)\n", bundlePath(), func() bool { _, e := os.Stat(bundlePath()); return e == nil }())
	ds := listSnapshotDirs()
	if len(ds) == 0 {
		fmt.Println("snapshots: (卷未挂载；看下面 last success)")
	} else {
		fmt.Printf("snapshots (%d): %s\n", len(ds), strings.Join(ds, ", "))
	}
	b, err := os.ReadFile(logFile())
	if err == nil {
		lastOK := ""
		for _, l := range strings.Split(string(b), "\n") {
			if strings.Contains(l, "OK snapshot ") {
				lastOK = strings.TrimSpace(l)
			}
		}
		if lastOK != "" {
			fmt.Println("last success:", lastOK)
		}
		lines := strings.Split(strings.TrimRight(string(b), "\n"), "\n")
		if len(lines) > 30 {
			lines = lines[len(lines)-30:]
		}
		fmt.Println("--- log tail ---")
		fmt.Println(strings.Join(lines, "\n"))
	}
	return 0
}

func cmdInstallAgent() int {
	exe, err := os.Executable()
	if err != nil {
		fmt.Println("ERROR: cannot find own executable:", err)
		return 1
	}
	plistPath := filepath.Join(homeDir(), "Library", "LaunchAgents", label+".plist")
	if err := os.MkdirAll(filepath.Dir(plistPath), 0755); err != nil {
		fmt.Println(err)
		return 1
	}
	_ = os.MkdirAll(filepath.Dir(logFile()), 0755)
	plist := fmt.Sprintf(`<?xml version="1.0" encoding="UTF-8"?>
<!DOCTYPE plist PUBLIC "-//Apple//DTD PLIST 1.0//EN" "http://www.apple.com/DTDs/PropertyList-1.0.dtd">
<plist version="1.0">
<dict>
  <key>Label</key><string>%s</string>
  <key>ProgramArguments</key>
  <array>
    <string>%s</string>
    <string>run</string>
  </array>
  <key>StartCalendarInterval</key>
  <dict>
    <key>Hour</key><integer>3</integer>
    <key>Minute</key><integer>30</integer>
  </dict>
  <key>StandardOutPath</key><string>%s</string>
  <key>StandardErrorPath</key><string>%s</string>
  <key>SoftResourceLimits</key>
  <dict>
    <key>NumberOfFiles</key><integer>65536</integer>
  </dict>
</dict>
</plist>
`, label, html.EscapeString(exe), html.EscapeString(logFile()), html.EscapeString(logFile()))
	if err := os.WriteFile(plistPath, []byte(plist), 0644); err != nil {
		fmt.Println(err)
		return 1
	}
	uid := fmt.Sprintf("gui/%d", os.Getuid())
	_ = exec.Command("launchctl", "bootout", uid+"/"+label).Run()
	if out, err := exec.Command("launchctl", "bootstrap", uid, plistPath).CombinedOutput(); err != nil {
		fmt.Println("launchctl bootstrap:", err, strings.TrimSpace(string(out)))
		return 1
	}
	fmt.Println("installed:", plistPath)
	fmt.Println("daily at 03:30;  log:", logFile())
	return 0
}

func cmdUninstallAgent() int {
	uid := fmt.Sprintf("gui/%d", os.Getuid())
	_ = exec.Command("launchctl", "bootout", uid+"/"+label).Run()
	plistPath := filepath.Join(homeDir(), "Library", "LaunchAgents", label+".plist")
	if err := os.Remove(plistPath); err != nil && !os.IsNotExist(err) {
		fmt.Println(err)
	}
	fmt.Println("uninstalled")
	return 0
}

func usage() {
	fmt.Println(`icloudsnap — iCloud Drive 内加密 sparsebundle 的时间点快照

用法:
  icloudsnap check           查看当前网关/SSID 是否判为移动热点
  icloudsnap run             跑一次快照（热点则跳过）
  icloudsnap status          看最近日志和已有快照
  icloudsnap install-agent   安装每天 03:30 的 LaunchAgent
  icloudsnap uninstall-agent 卸载 LaunchAgent
  icloudsnap set-passphrase  把稀疏包密码存进登录钥匙串（供无人值守挂载）
  icloudsnap refresh-lists   手动重生成软件清单（applications / homebrew / vst）

环境变量: ICLOUDSNAP_KEEP 保留快照数（默认 10）`)
}

func main() {
	if len(os.Args) < 2 {
		usage()
		return
	}
	switch os.Args[1] {
	case "run":
		os.Exit(cmdRun())
	case "check":
		os.Exit(cmdCheck())
	case "status":
		os.Exit(cmdStatus())
	case "install-agent":
		os.Exit(cmdInstallAgent())
	case "uninstall-agent":
		os.Exit(cmdUninstallAgent())
	case "set-passphrase":
		os.Exit(cmdSetPassphrase())
	case "refresh-lists":
		os.Exit(cmdRefreshLists())
	case "help", "-h", "--help":
		usage()
	default:
		fmt.Fprintf(os.Stderr, "unknown command: %s\n", os.Args[1])
		usage()
		os.Exit(2)
	}
}
