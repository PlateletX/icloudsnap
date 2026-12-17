# 备份清单（排除后）
> 生成 2026-12-17 14:15 · 总计 3.48 GiB（65,087 个文件） · 规则见 backup-excludes.txt

| 进入备份的顶层条目 | 大小 |
|---|---:|
| Library | 2.0G |
| .local | 727M |
| .dsh | 518M |
| .codex | 170M |
| .claude | 27M |
| .config | 14M |
| .cargo | 11M |
| Applications (Parallels) | 6M |
| Applications | 4M |
| .agents-anywhere | 3M |

**本轮新增排除（低价值缓存/可重建）**：Application Support 的 CloudDocs / FileProvider / SynologyDrive / Microsoft Edge；Containers 的 mediaanalysisd / photoanalysisd / wallpaper.agent；Group Containers 的 SiriTTS；Library/pnpm。

**已移出排除、重新纳入备份**：`~/Library/Keychains/login.keychain-db`（约 128KB；iCloud 钥匙串目录仍排除）。

**软件清单（随 ~/.local 一起备份）**：`~/.local/share/backup-manifests/` — `homebrew-list.txt`（`brew list` 原样输出，95 行）、`applications-list.tsv/.txt`（354 个 App：用户 138 + 系统 216）、`vst-plugin-list.md/.tsv`（119 个插件包：VST2 15 + VST3 47 + AU 57 + HAL 1；5 套音色库 71.4G）+ `make-vst-plugin-list.py`。其他 Homebrew 清单（Brewfile 等）已删。
