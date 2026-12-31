#!/usr/bin/env python3
"""校验打包产物是否包含关键文件。"""
import os
import sys
import tarfile
import zipfile

ROOT = os.path.dirname(os.path.dirname(os.path.abspath(__file__)))


def main():
    if len(sys.argv) != 2:
        sys.exit("用法：verify_package.py <target>")
    target = sys.argv[1]
    out = os.path.join(ROOT, "dist", target, "out")
    base = f"easytier-tailremote-client-{target}"

    if target.startswith("windows"):
        path = os.path.join(out, base + ".zip")
        with zipfile.ZipFile(path) as z:
            names = set(z.namelist())
        need = [
            f"{base}/etr-client.exe",
            f"{base}/easytier-core.exe",
            f"{base}/easytier-cli.exe",
            f"{base}/TailRemote/TailRemote.exe",
            f"{base}/LICENSE",
        ]
    else:
        path = os.path.join(out, base + ".tar.gz")
        with tarfile.open(path) as t:
            names = set(t.getnames())
        need = [
            f"{base}/bin/etr-client",
            f"{base}/bin/easytier-core",
            f"{base}/bin/easytier-cli",
            f"{base}/LICENSE",
            f"{base}/install.sh",
        ]
        if target != "linux-loong64":
            need.append(f"{base}/bin/tailremote")

    missing = [n for n in need if n not in names]
    if missing:
        print(f"缺少文件（{target}）：")
        for m in missing:
            print("  -", m)
        sys.exit(1)
    print(f"产物校验通过：{target}")


if __name__ == "__main__":
    main()
