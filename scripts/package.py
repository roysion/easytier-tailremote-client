#!/usr/bin/env python3
"""把 dist/<target>/bin 打包为发布产物。"""
import os
import sys
import tarfile
import zipfile

ROOT = os.path.dirname(os.path.dirname(os.path.abspath(__file__)))
EXTRA_FILES = ["LICENSE", "THIRD_PARTY_NOTICES.md", "README.md"]


def main():
    if len(sys.argv) != 2:
        sys.exit("用法：package.py <windows-amd64|linux-amd64|linux-arm64|linux-loong64>")
    target = sys.argv[1]
    base = os.path.join(ROOT, "dist", target)
    bin_dir = os.path.join(base, "bin")
    out_dir = os.path.join(base, "out")
    os.makedirs(out_dir, exist_ok=True)
    root_name = f"easytier-tailremote-client-{target}"

    if target.startswith("windows"):
        path = os.path.join(out_dir, root_name + ".zip")
        with zipfile.ZipFile(path, "w", zipfile.ZIP_DEFLATED) as z:
            for name in sorted(os.listdir(bin_dir)):
                full = os.path.join(bin_dir, name)
                if os.path.isdir(full):
                    for dp, _, files in os.walk(full):
                        for f in files:
                            p = os.path.join(dp, f)
                            arc = root_name + "/" + os.path.relpath(p, bin_dir).replace(os.sep, "/")
                            z.write(p, arc)
                else:
                    z.write(full, root_name + "/" + name)
            for extra in EXTRA_FILES:
                p = os.path.join(ROOT, extra)
                if os.path.exists(p):
                    z.write(p, os.path.join(root_name, extra))
        print("created", path)
        return

    path = os.path.join(out_dir, root_name + ".tar.gz")
    with tarfile.open(path, "w:gz") as t:
        for name in sorted(os.listdir(bin_dir)):
            full = os.path.join(bin_dir, name)
            t.add(full, arcname=os.path.join(root_name, "bin", name))
        for extra in EXTRA_FILES:
            p = os.path.join(ROOT, extra)
            if os.path.exists(p):
                t.add(p, arcname=os.path.join(root_name, extra))
        install = os.path.join(ROOT, "scripts", "install.sh")
        t.add(install, arcname=os.path.join(root_name, "install.sh"))
    print("created", path)


if __name__ == "__main__":
    main()
