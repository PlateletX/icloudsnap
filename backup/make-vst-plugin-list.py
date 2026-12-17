#!/usr/bin/env python3
"""扫描本机 VST/VST3/AU 插件与 ~/Music/VST 音色库，输出 vst-plugin-list.md / .tsv。

用法: python3 make-vst-plugin-list.py
"""
import os
import plistlib
import subprocess
import datetime

ROOTS = [
    ("VST2", "/Library/Audio/Plug-Ins/VST"),
    ("VST3", "/Library/Audio/Plug-Ins/VST3"),
    ("AU", "/Library/Audio/Plug-Ins/Components"),
]
HAL_DIR = "/Library/Audio/Plug-Ins/HAL"
LIB_DIR = os.path.expanduser("~/Music/VST")
OUT_MD = os.path.join(os.path.dirname(os.path.abspath(__file__)), "vst-plugin-list.md")
OUT_TSV = os.path.join(os.path.dirname(os.path.abspath(__file__)), "vst-plugin-list.tsv")


def find_bundles(root):
    found = []
    try:
        names = sorted(os.listdir(root))
    except OSError:
        return found
    for name in names:
        p = os.path.join(root, name)
        if os.path.isdir(p) and name.lower().endswith((".vst", ".vst3", ".component")):
            found.append(p)
        elif os.path.isdir(p):
            found.extend(find_bundles(p))
    return found


def read_meta(path):
    try:
        with open(os.path.join(path, "Contents", "Info.plist"), "rb") as f:
            d = plistlib.load(f)
    except Exception:
        d = {}
    fallback = os.path.splitext(os.path.basename(path))[0]
    name = (d.get("CFBundleName") or fallback).strip()
    ver = str(d.get("CFBundleShortVersionString") or d.get("CFBundleVersion") or "")
    bid = str(d.get("CFBundleIdentifier") or "")
    return name, ver, bid


def du_h(path):
    out = subprocess.check_output(["du", "-sk", path], stderr=subprocess.DEVNULL).split()[0]
    return int(out) * 1024


def fmt_size(n):
    return f"{n / 1024**3:.1f}G" if n >= 1024**3 else f"{n / 1024**2:.0f}M"


def main():
    rows = []
    for kind, root in ROOTS:
        for p in find_bundles(root):
            name, ver, bid = read_meta(p)
            rows.append((kind, name, ver, bid, p))

    hal = sorted(os.listdir(HAL_DIR)) if os.path.isdir(HAL_DIR) else []
    libs = []
    if os.path.isdir(LIB_DIR):
        for name in sorted(os.listdir(LIB_DIR)):
            p = os.path.join(LIB_DIR, name)
            if os.path.isdir(p) and not name.startswith("."):
                libs.append((name, du_h(p)))

    with open(OUT_TSV, "w", encoding="utf-8") as f:
        f.write("type\tname\tversion\tbundle_id\tpath\n")
        for r in rows:
            f.write("\t".join(r) + "\n")

    counts = {}
    for kind, *_ in rows:
        counts[kind] = counts.get(kind, 0) + 1
    now = datetime.datetime.now().strftime("%Y-%m-%d %H:%M")
    with open(OUT_MD, "w", encoding="utf-8") as f:
        f.write(f"# VST / 音频插件清单（{now} 生成）\n\n")
        f.write("> 用途：~/Music/VST 与插件本体已从备份排除，重装时照这份清单装回。\n\n")
        f.write("## 汇总\n\n")
        f.write(f"- VST2: {counts.get('VST2', 0)} 个（/Library/Audio/Plug-Ins/VST）\n")
        f.write(f"- VST3: {counts.get('VST3', 0)} 个（/Library/Audio/Plug-Ins/VST3）\n")
        f.write(f"- AU: {counts.get('AU', 0)} 个（/Library/Audio/Plug-Ins/Components）\n")
        f.write(f"- HAL 驱动: {', '.join(hal) if hal else '无'}\n")
        f.write(f"- ~/Music/VST 音色库: {len(libs)} 套，共 {fmt_size(sum(s for _, s in libs))}\n\n")

        for kind, _root in ROOTS:
            f.write(f"## {kind}（{counts.get(kind, 0)}）\n\n")
            f.write("| 名称 | 版本 | Bundle ID |\n|---|---|---|\n")
            for k, name, ver, bid, p in rows:
                if k == kind:
                    f.write(f"| {name} | {ver} | {bid} |\n")
            f.write("\n")

        f.write("## ~/Music/VST 音色库（已排除，需重装）\n\n")
        f.write("| 名称 | 大小 |\n|---|---:|\n")
        for name, sz in libs:
            f.write(f"| {name} | {fmt_size(sz)} |\n")

    print(f"wrote {OUT_MD} ({len(rows)} plugins, {len(libs)} libs)")
    print(f"wrote {OUT_TSV}")


if __name__ == "__main__":
    main()
