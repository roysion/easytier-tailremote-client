# 第三方组件声明

本软件（EasyTier Remote 客户端）以 **AGPL-3.0** 发布。发布包中包含以下第三方组件，均按其原许可证分发：

| 组件 | 版本 | 许可证 | 来源 | 说明 |
|---|---|---|---|---|
| EasyTier（`easytier-core` / `easytier-cli`） | v2.7.2 | LGPL-3.0 | <https://github.com/EasyTier/EasyTier> | 原样分发官方构建；Windows 包另含 `wintun.dll`、`Packet.dll`、`WinDivert64.sys` |
| TailRemote（Windows） | v2.5.1 | AGPL-3.0 | <https://github.com/LewisOrton/tailremote> | 原样分发官方 Windows x64 便携包 |
| TailRemoteX11（Linux） | v2.5.1-x11.1 | AGPL-3.0 | <https://github.com/iamcheyan/tailremotex11> | 用于麒麟/统信（X11 与 Wayland）。在 Debian 10（glibc 2.28）环境中从源码构建，构建脚本见 `scripts/build-tailremote-linux.sh` |
| go-qrcode | v0.0.0-20200617195104 | MIT | <https://github.com/skip2/go-qrcode> | 二维码生成 |
| golang.org/x/sys | v0.30.0 | BSD-3-Clause | <https://cs.opensource.google/go/x/sys> | Windows 系统调用封装 |
| Go 标准库 | Go 1.23+ | BSD-3-Clause | <https://go.dev> | 编译进客户端 |

许可证全文：

- AGPL-3.0：本仓库根目录 `LICENSE`
- LGPL-3.0：`licenses/LGPL-3.0.txt`
- TailRemote 的 AGPL-3.0 文本随其发行包提供（`TailRemote/LICENSE`）

对应源码：

- 本客户端：本仓库（AGPL-3.0）
- EasyTier：<https://github.com/EasyTier/EasyTier>（v2.7.2，LGPL-3.0）
- TailRemote：<https://github.com/LewisOrton/tailremote>（v2.5.1，AGPL-3.0）
- TailRemoteX11：<https://github.com/iamcheyan/tailremotex11>（标签 `v2.5.1-x11.1`，AGPL-3.0）

本客户端以独立进程方式调用上述程序。Linux 构建时对 TailRemoteX11 源码做了以下构建期兼容修改（补丁脚本公开在 `scripts/build-tailremote-linux.sh`，对应源码可从 fork 标签 `v2.5.1-x11.1` 获取）：

- 去掉 `-Werror`（兼容 gcc 8）
- `libX11 < 1.7` 时用 `XSetIOErrorHandler` 代替 `XSetIOErrorExitHandler`
- 旧版 libdrm/内核头缺少 `hdr_output_metadata` 时禁用 HDR 检测
- 旧版 Wayland 的 `wl_output_listener` / `wl_seat_listener` 缺少 `name` / `description` 成员时跳过对应回调
- 链接 `librt`（glibc 2.28 下 `shm_open` 在 librt 中）

Windows 版 EasyTier 与 TailRemote 均为官方原样分发，未修改。
