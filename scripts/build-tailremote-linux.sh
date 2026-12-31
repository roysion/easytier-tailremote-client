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
  build-essential cmake ninja-build pkg-config ca-certificates curl git perl \
  libwayland-dev wayland-protocols libdrm-dev \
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

# OpenSSL 3 静态库（Debian 10 只有 1.1；静态链接避免麒麟/统信缺少 libssl.so.3）
if [[ "$(pkg-config --modversion openssl 2>/dev/null || true)" != 3.* ]]; then
  cd /tmp
  curl -sSLO https://www.openssl.org/source/openssl-3.0.15.tar.gz
  tar xzf openssl-3.0.15.tar.gz
  cd openssl-3.0.15
  ./Configure --prefix=/usr/local --openssldir=/usr/local/ssl no-shared no-tests
  make -j"$(nproc)"
  make install_sw
  ldconfig
  cd /tmp
fi

# 固定使用 fork 的 v2.5.1-x11.1 标签
git clone --depth 1 --branch v2.5.1-x11.1 https://github.com/iamcheyan/tailremotex11.git /tmp/tailremote
# gcc 8 可能产生额外警告，去掉 -Werror 以免构建中断
sed -i 's/ -Werror//' /tmp/tailremote/linux/CMakeLists.txt

python3 - <<'PYPATCH'
import glob
import re

# 1) libX11 < 1.7 没有 XSetIOErrorExitHandler，回退到旧的 XSetIOErrorHandler
p = "/tmp/tailremote/linux/src/capture/tr_capture_x11_virtual.c"
s = open(p).read()
old = "    if (display) XSetIOErrorExitHandler(display, dispatch_x_io_exit, NULL);"
new = """#if defined(XLIB_MAJOR_VERSION) && (XLIB_MAJOR_VERSION > 1 || (XLIB_MAJOR_VERSION == 1 && XLIB_MINOR_VERSION >= 7))
    if (display) XSetIOErrorExitHandler(display, dispatch_x_io_exit, NULL);
#else
    if (display) XSetIOErrorHandler(dispatch_x_io_error);
    (void)dispatch_x_io_exit;
#endif"""
if old not in s:
    raise SystemExit("未找到 XSetIOErrorExitHandler 调用，请检查 fork 版本")
open(p, "w").write(s.replace(old, new))

# 2) 旧版 libdrm/内核头没有 hdr_output_metadata：禁用 HDR 检测
p = "/tmp/tailremote/linux/src/capture/drm/tr_capture_hdr_display.c"
s = open(p).read()
old_inc = "#include <drm.h>\n#include <drm_mode.h>\n"
new_inc = """#include <drm.h>
#include <drm_mode.h>
#if defined(__has_include)
#if __has_include(<drm/hdmi.h>)
#include <drm/hdmi.h>
#else
#define TR_NO_HDR_METADATA 1
#endif
#else
#define TR_NO_HDR_METADATA 1
#endif
"""
if old_inc not in s:
    raise SystemExit("未找到 drm include，请检查 fork 版本")
s = s.replace(old_inc, new_inc)
old_fn = """bool tr_capture_hdr_metadata(const void *data, size_t size) {
    struct hdr_output_metadata metadata;"""
new_fn = """bool tr_capture_hdr_metadata(const void *data, size_t size) {
#ifdef TR_NO_HDR_METADATA
    (void)data;
    (void)size;
    return false;
#else
    struct hdr_output_metadata metadata;"""
if old_fn not in s:
    raise SystemExit("未找到 tr_capture_hdr_metadata，请检查 fork 版本")
s = s.replace(old_fn, new_fn)
old_ret = """    return metadata.metadata_type == 0 && metadata.hdmi_metadata_type1.metadata_type == 0 &&
           metadata.hdmi_metadata_type1.eotf == 2;
}"""
new_ret = """    return metadata.metadata_type == 0 && metadata.hdmi_metadata_type1.metadata_type == 0 &&
           metadata.hdmi_metadata_type1.eotf == 2;
#endif
}"""
if old_ret not in s:
    raise SystemExit("未找到 tr_capture_hdr_metadata 返回，请检查 fork 版本")
s = s.replace(old_ret, new_ret)
old_conn = """static bool connector_hdr(int fd, uint32_t id) {
    struct drm_set_client_cap cap = {.capability = DRM_CLIENT_CAP_ATOMIC, .value = 1};"""
new_conn = """static bool connector_hdr(int fd, uint32_t id) {
#ifdef TR_NO_HDR_METADATA
    (void)fd;
    (void)id;
    return false;
#else
    struct drm_set_client_cap cap = {.capability = DRM_CLIENT_CAP_ATOMIC, .value = 1};"""
if old_conn not in s:
    raise SystemExit("未找到 connector_hdr，请检查 fork 版本")
s = s.replace(old_conn, new_conn)
old_conn_ret = """    return ioctl(fd, DRM_IOCTL_MODE_GETPROPBLOB, &blob) == 0 &&
           tr_capture_hdr_metadata(&metadata, blob.length);
}"""
new_conn_ret = """    return ioctl(fd, DRM_IOCTL_MODE_GETPROPBLOB, &blob) == 0 &&
           tr_capture_hdr_metadata(&metadata, blob.length);
#endif
}"""
if old_conn_ret not in s:
    raise SystemExit("未找到 connector_hdr 返回，请检查 fork 版本")
s = s.replace(old_conn_ret, new_conn_ret)
open(p, "w").write(s)

# 3) glibc 2.28 下 shm_open/shm_unlink 在 librt 中
p = "/tmp/tailremote/linux/CMakeLists.txt"
s = open(p).read()
old = """  dl
  pthread
  m
)"""
new = """  dl
  pthread
  m
  rt
)"""
if old not in s:
    raise SystemExit("未找到 tailremote 链接库列表，请检查 fork 版本")
s = s.replace(old, new)
open(p, "w").write(s)

# 4) 旧版 wayland（< 1.20）的 wl_output_listener / wl_seat_listener 没有 name/description
def guard(text, struct_name, members):
    pattern = re.compile(r'(struct ' + struct_name + r'\s+\w+\s*=\s*\{)(.*?)(\n\};)', re.S)

    def repl(m):
        head, body, tail = m.group(1), m.group(2), m.group(3)
        for member, macro in members:
            body = re.sub(
                r'(?m)^(\s*)\.' + member + r'\s*=.*$',
                lambda mm, macro=macro: mm.group(1) + "#ifdef " + macro + "\n" + mm.group(0) + "\n" + mm.group(1) + "#endif",
                body,
            )
        return head + body + tail

    return pattern.sub(repl, text)

patched = 0
for p in glob.glob("/tmp/tailremote/linux/src/**/*.c", recursive=True):
    s = open(p).read()
    s2 = guard(s, "wl_output_listener", [("name", "WL_OUTPUT_NAME_SINCE_VERSION"), ("description", "WL_OUTPUT_DESCRIPTION_SINCE_VERSION")])
    s2 = guard(s2, "wl_seat_listener", [("name", "WL_SEAT_NAME_SINCE_VERSION")])
    if s2 != s:
        open(p, "w").write(s2)
        patched += 1
print(f"已应用国产系统兼容补丁（Wayland 监听器：{patched} 个文件）")
PYPATCH

cmake -S /tmp/tailremote/linux -B /tmp/tailremote/linux/build -G Ninja \
  -DCMAKE_BUILD_TYPE=Release \
  -DCMAKE_PREFIX_PATH=/usr/local \
  -DOPENSSL_ROOT_DIR=/usr/local \
  -DOPENSSL_USE_STATIC_LIBS=ON \
  -DTAILREMOTE_VERSION=2.5.1-x11.1
cmake --build /tmp/tailremote/linux/build --target tailremote -j"$(nproc)"

install -m 755 /tmp/tailremote/linux/build/tailremote "/src/dist/${TARGET}/bin/tailremote"
# 确认没有链接共享 OpenSSL（麒麟/统信通常没有 libssl.so.3）
if ldd "/src/dist/${TARGET}/bin/tailremote" 2>/dev/null | grep -qE 'libssl|libcrypto'; then
  echo "错误：TailRemote 仍链接共享 OpenSSL，请检查静态链接" >&2
  exit 1
fi
echo "TailRemote 已构建：/src/dist/${TARGET}/bin/tailremote"
