#!/usr/bin/env python3
"""扫描本机已安装 App，输出 applications-list.tsv / .txt（供备份清单使用）。"""
import csv
import os
import plistlib

ROOTS = [
    ("/Applications", "user"),
    (os.path.expanduser("~/Applications"), "user"),
    (os.path.expanduser("~/Applications (Parallels)"), "user"),
    ("/System/Applications", "system"),
    ("/System/Library/CoreServices", "system"),
]


def main():
    rows = []
    seen = set()
    for root, src in ROOTS:
        if not os.path.isdir(root):
            continue
        for cur, dirs, files in os.walk(root):
            for d in list(dirs):
                if d.lower().endswith(".app"):
                    p = os.path.join(cur, d)
                    if p in seen:
                        continue
                    seen.add(p)
                    info = {}
                    try:
                        with open(os.path.join(p, "Contents", "Info.plist"), "rb") as f:
                            info = plistlib.load(f)
                    except Exception:
                        pass
                    name = info.get("CFBundleDisplayName") or info.get("CFBundleName") or d[:-4]
                    ver = info.get("CFBundleShortVersionString") or info.get("CFBundleVersion") or ""
                    bid = info.get("CFBundleIdentifier") or ""
                    rows.append((src, name, ver, bid, p))
                    dirs.remove(d)

    rows.sort(key=lambda x: (x[0], x[1].lower()))
    outdir = os.path.dirname(os.path.abspath(__file__))
    with open(os.path.join(outdir, "applications-list.tsv"), "w", newline="", encoding="utf-8") as f:
        w = csv.writer(f, delimiter="\t")
        w.writerow(["source", "name", "version", "bundle_id", "path"])
        w.writerows(rows)
    with open(os.path.join(outdir, "applications-list.txt"), "w", encoding="utf-8") as f:
        f.write("# 已安装应用清单 (name | version | bundle_id | path)\n")
        for src, name, ver, bid, p in rows:
            f.write(f"{src}\t{name}\t{ver}\t{bid}\t{p}\n")
    print(f"wrote {len(rows)} apps")


if __name__ == "__main__":
    main()
