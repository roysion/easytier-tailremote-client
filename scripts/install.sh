#!/usr/bin/env bash
# 麒麟/统信安装脚本：把客户端安装到 /opt/easytier-remote 并创建应用菜单项。
# 用法：在解压后的目录中执行 sudo ./install.sh
set -euo pipefail

if [[ $EUID -ne 0 ]]; then
  echo "请使用 root 运行：sudo ./install.sh" >&2
  exit 1
fi

SCRIPT_DIR=$(cd "$(dirname "$0")" && pwd)
DEST=/opt/easytier-remote

install -d "$DEST"
cp -a "$SCRIPT_DIR/bin/." "$DEST/"
chmod +x "$DEST/etr-client" "$DEST/easytier-core" "$DEST/easytier-cli" 2>/dev/null || true
if [[ -f "$DEST/tailremote" ]]; then
  chmod +x "$DEST/tailremote"
fi
ln -sf "$DEST/etr-client" /usr/local/bin/etr-client

cat > /usr/share/applications/easytier-remote.desktop <<'EOF'
[Desktop Entry]
Type=Application
Name=EasyTier Remote
Comment=EasyTier + TailRemote 集成客户端
Exec=/opt/easytier-remote/etr-client
Terminal=false
Categories=Network;
EOF

echo "已安装到 $DEST"
echo "运行 etr-client 打开管理界面；在界面中激活授权并开启开机启动。"
