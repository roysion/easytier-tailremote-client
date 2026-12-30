# EasyTier Remote 客户端

把 **EasyTier 组网** 与 **TailRemote 远程桌面** 集成到一个便携客户端里：

- 打开即加入你的 EasyTier 网络，并自动启动 TailRemote 主机；
- 界面显示虚拟 IP、在线节点、TailRemote 访问地址和二维码；
- 用任意设备的浏览器即可远程控制这台电脑（不需要安装观看端）；
- 首次使用需要**硬件码授权**：把硬件码发给管理员，管理员在 GitHub 上签发授权码，粘贴后激活；
- 可选择开机自启（EasyTier 为系统服务/计划任务，TailRemote 与客户端为登录后自启）；
- 授权码内可携带 EasyTier 网络配置，网络密钥不写进公开的客户端二进制。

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
- `easytier-tailremote-client-linux-amd64.tar.gz`：解压后执行 `sudo ./install.sh`（或直接运行 `bin/etr-client`）
- `easytier-tailremote-client-linux-arm64.tar.gz`：同上
- `easytier-tailremote-client-linux-loong64.tar.gz`：同上（不含 TailRemote）

## 首次使用（普通用户）

1. 解压并运行客户端（Windows 双击 `etr-client.exe`，Linux 运行 `bin/etr-client` 或 `etr-client`）。
2. 浏览器会打开本地管理界面，复制「本机硬件码（申请码）」。
3. 把硬件码发给管理员，管理员签发授权码后，把授权码粘贴到「授权」区域并点击「激活」。
4. 激活后，EasyTier 配置已自动生成；在「设置」中开启需要的开机启动项。
5. 在「EasyTier 网络」中点击「启动」（或重启电脑让开机服务自动启动）。
6. 在「TailRemote 远程桌面」中点击「启动」，把显示的访问地址发给你的观看设备，用浏览器打开即可。

观看设备需要先加入同一个 EasyTier 网络，然后在浏览器打开 TailRemote 地址。

## 管理员如何签发授权

授权签发在**公开仓库**的 Actions 中完成（公开仓库 Actions 免费）；网络配置和授权码存放在**私有仓库**中，避免密钥出现在公开日志里：

1. 先编辑私有仓库的 [config.json](https://github.com/roysion/easytier-tailremote-license/blob/main/config.json)，填写真实的 `network_name`、`network_secret`、`peers`（对端地址）、`ipv4`（留空=DHCP）、`hostname`（留空=系统主机名）、`listeners`（留空=默认）。
2. 打开公开仓库的 [sign-license 工作流](https://github.com/roysion/easytier-tailremote-client/actions/workflows/sign-license.yml)，点击 **Run workflow**，填写：
   - `hwid`：客户端的硬件码（必填）
   - `name`：机器备注名
   - `expires`：到期时间 `YYYY-MM-DD`，留空为永久
   - `direct_port`：TailRemote 直连端口，默认 `7444`
3. 运行完成后，授权码会写入私有仓库的 `licenses/<硬件码>.txt`（[查看](https://github.com/roysion/easytier-tailremote-license/tree/main/licenses)），打开复制内容发给用户。

签名私钥 `LICENSE_SIGNING_KEY` 与写入私有仓库的部署密钥 `LICENSE_DELIVERY_KEY` 保存在公开仓库的 Secrets 中；私钥不要提交到任何仓库。轮换密钥时需同时更新客户端公钥并重新发布。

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
go build -o bin/etr-sign ./cmd/etr-sign
python3 scripts/fetch_deps.py linux-amd64
python3 scripts/package.py linux-amd64
```

## 目录结构

```
cmd/etr-client        客户端入口
cmd/etr-sign          授权签发工具
internal/hwid         硬件码采集
internal/license      授权码签发/验签
internal/config       本地配置
internal/easytier     EasyTier 配置与进程管理
internal/tailremote   TailRemote 管理
internal/autostart    开机服务/自启
internal/elevate      管理员提权
internal/server       本地管理界面 API
internal/webui        内嵌网页界面
scripts/              依赖下载、TailRemote 构建、打包、安装
.github/workflows/    CI 构建与发布
deps.lock.json        上游版本与校验和
```

## 安全说明

- 授权码使用 Ed25519 签名，客户端离线验签，绑定硬件码与有效期。
- 授权码内包含 EasyTier 网络配置（含网络密钥）。拿到授权码的人可以提取密钥；请妥善保管授权码，并定期更换网络密钥。
- 客户端开源，授权校验可被绕过，它属于管理与授权机制，不是强 DRM。
- 自编译的 exe 没有代码签名，Windows SmartScreen 可能提示“未知发布者”。

## 已知限制

- TailRemote 不支持 32 位系统，本项目不提供 32 位版本。
- 麒麟/统信的 TailRemote 使用社区 X11 分支（AGPL-3.0），构建时针对旧版 libX11 / Wayland / libdrm 做了兼容补丁（详见 `scripts/build-tailremote-linux.sh`），HDR 检测在旧系统上自动禁用；需实机验证。
- 龙芯 loongarch64 暂不含 TailRemote（只含客户端与 EasyTier）。
- 麒麟/统信尚未在真实机器上验证；Windows 版也未在真实机器上运行过（仅在 CI 中完成交叉编译与打包）。
- EasyTier 正常模式需要创建 TUN 设备，Windows 需要管理员权限；无管理员时只能使用无 TUN 模式（功能受限）。
- Windows 客户端目前用浏览器打开管理界面，WebView2 原生窗口为后续增强。

## 许可证

AGPL-3.0，见 [LICENSE](LICENSE)。第三方组件见 [THIRD_PARTY_NOTICES.md](THIRD_PARTY_NOTICES.md)。
