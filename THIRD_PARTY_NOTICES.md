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

本客户端仅以独立进程方式调用上述程序，未修改其源码（Linux 构建时仅去掉 `-Werror` 以兼容 Debian 10 的 gcc 8，不影响程序行为）。
