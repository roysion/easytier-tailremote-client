#!/usr/bin/env python3
"""下载并校验固定版本的上游二进制，放入 dist/<target>/bin。"""
import hashlib
import json
import os
import shutil
import sys
import tempfile
import urllib.request
import zipfile

# Windows 控制台默认 cp1252，避免打印中文时报 UnicodeEncodeError
for _stream in (sys.stdout, sys.stderr):
    try:
        _stream.reconfigure(encoding="utf-8")
    except Exception:
        pass

ROOT = os.path.dirname(os.path.dirname(os.path.abspath(__file__)))
LOCK_PATH = os.path.join(ROOT, "deps.lock.json")

EASYTIER_WINDOWS_FILES = {
    "easytier-core.exe",
    "easytier-cli.exe",
    "wintun.dll",
    "Packet.dll",
    "WinDivert64.sys",
}
EASYTIER_LINUX_FILES = {"easytier-core", "easytier-cli"}


def sha256(path):
    h = hashlib.sha256()
    with open(path, "rb") as f:
        for chunk in iter(lambda: f.read(1 << 20), b""):
            h.update(chunk)
    return h.hexdigest()


def download(url, dest):
    print(f"下载 {url}")
    req = urllib.request.Request(url, headers={"User-Agent": "easytier-tailremote-client-build"})
    with urllib.request.urlopen(req, timeout=180) as resp, open(dest, "wb") as f:
        shutil.copyfileobj(resp, f)


def fetch_verified(url, expected, cache_dir=None):
    if cache_dir is None:
        cache_dir = os.path.join(tempfile.gettempdir(), "etr-deps")
    os.makedirs(cache_dir, exist_ok=True)
    path = os.path.join(cache_dir, url.rsplit("/", 1)[-1])
    if not os.path.exists(path) or sha256(path) != expected:
        download(url, path)
    got = sha256(path)
    if got != expected:
        sys.exit(f"SHA256 校验失败：{url}\n  期望 {expected}\n  实际 {got}")
    print(f"SHA256 校验通过：{os.path.basename(path)}")
    return path


def extract_matching(zip_path, dest, wanted):
    os.makedirs(dest, exist_ok=True)
    with zipfile.ZipFile(zip_path) as z:
        for info in z.infolist():
            if info.is_dir():
                continue
            name = os.path.basename(info.filename)
            if name in wanted:
                with z.open(info) as src, open(os.path.join(dest, name), "wb") as dst:
                    shutil.copyfileobj(src, dst)


def extract_tailremote(zip_path, dest):
    """把 TailRemote/ 目录原样解压到 dest/TailRemote。"""
    target = os.path.join(dest, "TailRemote")
    if os.path.isdir(target):
        shutil.rmtree(target)
    os.makedirs(target, exist_ok=True)
    with zipfile.ZipFile(zip_path) as z:
        for info in z.infolist():
            if info.is_dir():
                continue
            if not info.filename.startswith("TailRemote/"):
                continue
            rel = info.filename[len("TailRemote/"):]
            out = os.path.join(target, rel)
            os.makedirs(os.path.dirname(out), exist_ok=True)
            with z.open(info) as src, open(out, "wb") as dst:
                shutil.copyfileobj(src, dst)


def main():
    if len(sys.argv) != 2:
        sys.exit("用法：fetch_deps.py <windows-amd64|linux-amd64|linux-arm64|linux-loong64>")
    target = sys.argv[1]
    lock = json.load(open(LOCK_PATH, encoding="utf-8"))
    out = os.path.join(ROOT, "dist", target, "bin")
    os.makedirs(out, exist_ok=True)

    et = lock["easytier"]
    asset = et["assets"][target]
    et_zip = fetch_verified(et["base"] + asset["file"], asset["sha256"])
    extract_matching(et_zip, out, EASYTIER_WINDOWS_FILES if target.startswith("windows") else EASYTIER_LINUX_FILES)

    if target.startswith("windows"):
        tr = lock["tailremote"]
        tr_asset = tr["assets"][target]
        tr_zip = fetch_verified(tr["base"] + tr_asset["file"], tr_asset["sha256"])
        extract_tailremote(tr_zip, out)

    print(f"已准备 {target} 的依赖到 {out}")


if __name__ == "__main__":
    main()
