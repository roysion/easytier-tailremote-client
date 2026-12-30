#!/usr/bin/env bash
# 在 Debian 10 容器（glibc 2.28）中构建 TailRemoteX11 分支，供麒麟/统信使用。
# 用法：bash scripts/build-tailremote-linux.sh linux-amd64
set -euo pipefail

TARGET="${1:?usage: build-tailremote-linux.sh <linux-amd64|linux-arm64|linux-loong64>}"
if [[ "$TARGET" == "linux-loong64" ]]; then
  echo "TailRemote 暂不支持 loongarch64，跳过（包内只含 EasyTier 与客户端）。"
  exit 0
fi

export DEBIAN_FRONTEND=noninteractive
# Debian 10 已 EOL，软件源迁移到 archive.debian.org
sed -i -e 's|http://deb.debian.org|http://archive.debian.org|g' -e 's|http://security.debian.org|http://archive.debian.org|g' /etc/apt/sources.list
sed -i '/buster-updates/d' /etc/apt/sources.list
echo 'Acquire::Check-Valid-Until "false";' > /etc/apt/apt.conf.d/99no-check-valid-until
apt-get update
apt-get install -y --no-install-recommends \
  build-essential cmake ninja-build pkg-config ca-certificates curl git \
  libssl-dev libwayland-dev wayland-protocols libdrm-dev \
  libx11-dev libxext-dev libxfixes-dev libxdamage-dev libxrandr-dev libxtst-dev libxss-dev \
  libpam0g-dev libsystemd-dev libxkbcommon-dev libva-dev libgbm-dev libx264-dev \
  xclip python3

# 新版 CMake（Debian 10 自带 3.13，TailRemote 需要 3.20+）
ARCH=$(dpkg --print-architecture)
case "$ARCH" in
  amd64) CMAKE_ARCH=x86_64 ;;
  arm64) CMAKE_ARCH=aarch64 ;;
  *) echo "不支持的架构：$ARCH"; exit 1 ;;
esac
if ! cmake --version | grep -qE 'version 3\.(2[0-9]|[3-9][0-9])'; then
  curl -sSL -o /tmp/cmake.tar.gz \
    "https://github.com/Kitware/CMake/releases/download/v3.28.3/cmake-3.28.3-linux-${CMAKE_ARCH}.tar.gz"
  tar -C /usr/local --strip-components=1 -xzf /tmp/cmake.tar.gz
  hash -r
fi

# OpenSSL 3（Debian 10 只有 1.1；TailRemote 的 TailRTC 要求 OpenSSL 3.0+）
if [[ "$(pkg-config --modversion openssl 2>/dev/null || true)" != 3.* ]]; then
  cd /tmp
  curl -sSLO https://www.openssl.org/source/openssl-3.0.15.tar.gz
  tar xzf openssl-3.0.15.tar.gz
  cd openssl-3.0.15
  ./Configure --prefix=/usr/local --openssldir=/usr/local/ssl shared no-tests
  make -j"$(nproc)"
  make install_sw
  ldconfig
  cd /tmp
fi
export PKG_CONFIG_PATH="/usr/local/lib/pkgconfig${PKG_CONFIG_PATH:+:$PKG_CONFIG_PATH}"

# 固定使用 fork 的 v2.5.1-x11.1 标签
git clone --depth 1 --branch v2.5.1-x11.1 https://github.com/iamcheyan/tailremotex11.git /tmp/tailremote
# gcc 8 可能产生额外警告，去掉 -Werror 以免构建中断
sed -i 's/ -Werror//' /tmp/tailremote/linux/CMakeLists.txt

# libX11 < 1.7（Debian 10 / 麒麟 V10 / 统信 UOS 20）没有 XSetIOErrorExitHandler，
# 回退到旧的 XSetIOErrorHandler，保证能在国产系统上运行。
python3 - <<'PYPATCH'
p = "/tmp/tailremote/linux/src/capture/tr_capture_x11_virtual.c"
s = open(p).read()
old = "    if (display) XSetIOErrorExitHandler(display, dispatch_x_io_exit, NULL);"
new = """#if defined(XLIB_MAJOR_VERSION) && (XLIB_MAJOR_VERSION > 1 || (XLIB_MAJOR_VERSION == 1 && XLIB_MINOR_VERSION >= 7))
    if (display) XSetIOErrorExitHandler(display, dispatch_x_io_exit, NULL);
#else
    /* libX11 < 1.7：回退到全局错误处理器 */
    if (display) XSetIOErrorHandler(dispatch_x_io_error);
    (void)dispatch_x_io_exit;
#endif"""
if old not in s:
    raise SystemExit("未找到 XSetIOErrorExitHandler 调用，请检查 fork 版本")
s = s.replace(old, new)
open(p, "w").write(s)
print("已应用 libX11 < 1.7 兼容补丁")
PYPATCH

cmake -S /tmp/tailremote/linux -B /tmp/tailremote/linux/build -G Ninja \
  -DCMAKE_BUILD_TYPE=Release \
  -DCMAKE_PREFIX_PATH=/usr/local \
  -DTAILREMOTE_VERSION=2.5.1-x11.1
cmake --build /tmp/tailremote/linux/build -j"$(nproc)"

install -m 755 /tmp/tailremote/linux/build/tailremote "/src/dist/${TARGET}/bin/tailremote"
echo "TailRemote 已构建：/src/dist/${TARGET}/bin/tailremote"
