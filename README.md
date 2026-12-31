# EasyTier Remote 客户端

把 **EasyTier 组网** 与 **TailRemote 远程桌面** 集成到一个便携客户端里：

- 打开即加入你的 EasyTier 网络，并自动启动 TailRemote 主机；
- 界面显示虚拟 IP、在线节点、TailRemote 访问地址和二维码；
- 用任意设备的浏览器即可远程控制这台电脑（不需要安装观看端）；
- 网络配置在客户端内填写，保存在本机；**不需要授权码**；
- 可选择开机自启（EasyTier 为系统服务/计划任务，TailRemote 与客户端为登录后自启）。

> 本客户端以 **AGPL-3.0** 发布，内置 EasyTier（LGPL-3.0）与 TailRemote（AGPL-3.0）。

## 支持平台

| 平台 | 架构 | 组件 | 状态 |
|---|---|---|---|
| Windows 10/11 | x64 | 客户端 + EasyTier + TailRemote | 主要目标 |
| 麒麟 V10（X11/UKUI） | x86_64、arm64 | 客户端 + EasyTier + TailRemoteX11 | 需实机验证 |
| 统信 UOS 20（X11/DDE） | x86_64、arm64 | 客户端 + EasyTier + TailRemoteX11 | 需实机验证 |
| 麒麟/统信（Wayland 会话） | x86_64、arm64 | 客户端 + EasyTier + TailRemoteX11 | 需实机验证 |
| 麒麟/统信 | loongarch64（龙芯） | 客户端 + EasyTier | TailRemote 暂未适配 |

> TailRemote 官方仅支持 Windows 10/11 x64、Linux Wayland，不支持 X11 和 32 位系统。麒麟/统信默认的 X11 桌面使用社区分支 TailRemoteX11，并在 Debian 10（glibc 2.28）环境中重新编译。

## 下载

前往本仓库的 [Releases](https://github.com/roysion/easytier-tailremote-client/releases) 下载对应压缩包：

- `easytier-tailremote-client-windows-amd64.zip`：解压后直接运行 `etr-client.exe`
- `easytier-tailremote-client-windows-amd64-setup.exe`：Windows 安装包（Inno Setup）
- `easytier-tailremote-client-linux-amd64.tar.gz`：解压后执行 `sudo ./install.sh`（或直接运行 `bin/etr-client`）
- `easytier-tailremote-client-linux-arm64.tar.gz`：同上
- `easytier-tailremote-client-linux-loong64.tar.gz`：同上（不含 TailRemote）
- `easytier-tailremote-client_<版本>_<架构>.deb` / `easytier-tailremote-client-<版本>.<架构>.rpm`：麒麟/统信安装包

## 首次使用

1. 解压并运行客户端（Windows 双击 `etr-client.exe`，Linux 运行 `bin/etr-client` 或 `etr-client`）。
2. 浏览器会打开本地管理界面。
3. 在「EasyTier 网络设置」中填写：
   - **网络名称**（必填）
   - **网络密钥**（与其它节点一致）
   - **对端地址**（每行一个或逗号分隔，例如 `tcp://public.easytier.top:11010`）
   - **虚拟 IPv4**（留空=DHCP，例如 `10.144.144.10/24`）
   - **虚拟主机名**（留空=系统主机名）
   - **监听地址**（留空=默认 `tcp://0.0.0.0:11010,udp://0.0.0.0:11010`）
   
   点击「保存网络配置」，客户端会生成 `easytier.toml`；已运行时可直接点「保存并重启 EasyTier」应用新配置。
4. 在「设置」中开启需要的开机启动项（EasyTier 开机启动需要管理员权限）。
5. 在「EasyTier 网络」中点击「启动」（或重启电脑让开机服务自动启动）。
6. 在「TailRemote 远程桌面」中点击「启动」，把显示的访问地址发给你的观看设备，用浏览器打开即可。

观看设备需要先加入同一个 EasyTier 网络，然后在浏览器打开 TailRemote 地址。

> 修改网络配置后，已运行的 EasyTier 服务需要停止再启动才会使用新配置。

## 更新与诊断

- 「设置」里的「检查更新」会查询 GitHub Releases 最新版本；有新版会显示下载链接。
- 「导出诊断包」会下载 zip（状态、配置、日志、版本），其中网络密钥已脱敏。
- 管理界面首次打开使用一次性 token，之后使用本机会话 Cookie；`ui.url` 只保存在本机数据目录（0600 权限）。

## 构建

推送代码或手动触发 **Actions → build** 即可免费构建四个目标（公开仓库的标准 runner 免费）：

| 目标 | Runner | 说明 |
|---|---|---|
| windows-amd64 | windows-latest | 客户端 + EasyTier + TailRemote |
| linux-amd64 | ubuntu-24.04 | 客户端 + EasyTier；TailRemote 在 Debian 10 容器中构建 |
| linux-arm64 | ubuntu-24.04-arm | 同上（arm64） |
| linux-loong64 | ubuntu-24.04 | 客户端 + EasyTier（交叉编译），不含 TailRemote |

推送 `v*` 标签会触发 **release** 工作流并创建 GitHub Release。

上游版本与 SHA256 锁定在 `deps.lock.json`，构建时自动下载并校验。

### 本地构建（Linux）

```bash
go build -o bin/etr-client ./cmd/etr-client
python3 scripts/fetch_deps.py linux-amd64
python3 scripts/package.py linux-amd64
```

## 目录结构

```
cmd/etr-client        客户端入口
internal/config       本地配置（含 EasyTier 网络配置）
internal/easytier     EasyTier 配置与进程管理
internal/tailremote   TailRemote 管理
internal/autostart    开机服务/自启
internal/elevate      管理员提权
internal/update       检查 GitHub Releases 更新
internal/logutil      日志轮转
internal/server       本地管理界面 API
internal/webui        内嵌网页界面
packaging/            Windows 安装包（Inno Setup）与 Linux 打包（nfpm）
scripts/              依赖下载、TailRemote 构建、打包、安装、产物校验
.github/workflows/    CI 构建与发布
deps.lock.json        上游版本与校验和
```

## 安全说明

- 管理界面只监听 `127.0.0.1`，并使用随机 token 保护；网络配置（含 EasyTier 网络密钥）保存在本机 `config.json`（Windows 为 `%APPDATA%\EasyTierRemote`，Linux 为 `~/.config/EasyTierRemote`），请妥善保管。
- 客户端是开源的，网络配置保存在本机；它不是权限控制系统。
- 自编译的 exe 没有代码签名，Windows SmartScreen 可能提示“未知发布者”。

## 已知限制

- TailRemote 不支持 32 位系统，本项目不提供 32 位版本。
- 麒麟/统信的 TailRemote 使用社区 X11 分支（AGPL-3.0），构建时针对旧版 libX11 / Wayland / libdrm 做了兼容补丁（详见 `scripts/build-tailremote-linux.sh`），HDR 检测在旧系统上自动禁用；需实机验证。
- 龙芯 loongarch64 暂不含 TailRemote（只含客户端与 EasyTier）。
- 麒麟/统信尚未在真实机器上验证；Windows 版也未在真实机器上运行过（仅在 CI 中完成交叉编译与打包）。
- EasyTier 正常模式需要创建 TUN 设备，Windows 需要管理员权限；无管理员时只能使用无 TUN 模式（功能受限）。
- Windows 客户端目前用浏览器打开管理界面，WebView2 原生窗口为后续增强。
- Windows 目前使用计划任务（SYSTEM）而不是 Windows 服务；后续可改为服务以获得更好的崩溃重启。
- 客户端未做代码签名，SmartScreen 可能提示“未知发布者”。
- 自动更新目前只做“检查 + 下载链接”，没有自动替换二进制。

## 许可证

AGPL-3.0，见 [LICENSE](LICENSE)。第三方组件见 [THIRD_PARTY_NOTICES.md](THIRD_PARTY_NOTICES.md)。
