//go:build linux

// Package autostart 管理 EasyTier 开机服务、TailRemote 与客户端自身的开机自启。
package autostart

import (
	"context"
	"fmt"
	"os"
	"os/exec"
	"path/filepath"
	"strings"
	"time"

	"github.com/roysion/easytier-tailremote-client/internal/tailremote"
)

const (
	unitPath = "/etc/systemd/system/easytier-remote.service"
	unitName = "easytier-remote.service"
)

func runSystemctl(args ...string) ([]byte, error) {
	ctx, cancel := context.WithTimeout(context.Background(), 20*time.Second)
	defer cancel()
	return exec.CommandContext(ctx, "systemctl", args...).CombinedOutput()
}

// InstallService 写入 systemd 服务并启用（需要 root 权限）。
func InstallService(corePath, configPath, _ string) error {
	unit := fmt.Sprintf(`[Unit]
Description=EasyTier (EasyTierRemote)
After=network-online.target
Wants=network-online.target

[Service]
Type=simple
ExecStart="%s" -c "%s"
Restart=on-failure
RestartSec=5

[Install]
WantedBy=multi-user.target
`, corePath, configPath)
	if err := os.WriteFile(unitPath, []byte(unit), 0o644); err != nil {
		return fmt.Errorf("写入 systemd 服务失败：%w", err)
	}
	if out, err := runSystemctl("daemon-reload"); err != nil {
		return fmt.Errorf("systemctl daemon-reload 失败：%v: %s", err, out)
	}
	if out, err := runSystemctl("enable", "--now", unitName); err != nil {
		return fmt.Errorf("启用 EasyTier 服务失败：%v: %s", err, out)
	}
	return nil
}

// RemoveService 停止并删除 systemd 服务（需要 root 权限）。
func RemoveService() error {
	_, _ = runSystemctl("disable", "--now", unitName)
	if err := os.Remove(unitPath); err != nil && !os.IsNotExist(err) {
		return err
	}
	_, _ = runSystemctl("daemon-reload")
	return nil
}

// ServiceInstalled 判断 systemd 服务文件是否存在。
func ServiceInstalled() bool {
	_, err := os.Stat(unitPath)
	return err == nil
}

// StartService 启动 EasyTier 服务（需要 root 权限）。
func StartService() error {
	out, err := runSystemctl("start", unitName)
	if err != nil {
		return fmt.Errorf("启动 EasyTier 服务失败：%v: %s", err, out)
	}
	return nil
}

// StopService 停止 EasyTier 服务（需要 root 权限）。
func StopService() error {
	out, err := runSystemctl("stop", unitName)
	if err != nil {
		return fmt.Errorf("停止 EasyTier 服务失败：%v: %s", err, out)
	}
	return nil
}

func autostartFile() string {
	home, err := os.UserHomeDir()
	if err != nil {
		home = "."
	}
	return filepath.Join(home, ".config", "autostart", "easytier-remote.desktop")
}

// RestartService 重启 EasyTier 服务（需要 root 权限）。
func RestartService() error {
	out, err := runSystemctl("restart", unitName)
	if err != nil {
		return fmt.Errorf("重启 EasyTier 服务失败：%v: %s", err, out)
	}
	return nil
}

// EnableClient 写入桌面自启项。
func EnableClient() error {
	exe, err := os.Executable()
	if err != nil {
		return err
	}
	content := fmt.Sprintf(`[Desktop Entry]
Type=Application
Name=EasyTier Remote
Comment=EasyTier + TailRemote 集成客户端
Exec="%s" --minimized
Terminal=false
X-GNOME-Autostart-enabled=true
`, exe)
	path := autostartFile()
	if err := os.MkdirAll(filepath.Dir(path), 0o755); err != nil {
		return err
	}
	return os.WriteFile(path, []byte(content), 0o644)
}

// DisableClient 删除桌面自启项。
func DisableClient() error {
	err := os.Remove(autostartFile())
	if err != nil && !os.IsNotExist(err) {
		return err
	}
	return nil
}

// ClientEnabled 判断桌面自启项是否存在。
func ClientEnabled() bool {
	_, err := os.Stat(autostartFile())
	return err == nil
}

func tailRemoteUnitPath() string {
	home, err := os.UserHomeDir()
	if err != nil {
		home = "."
	}
	return filepath.Join(home, ".config", "systemd", "user", tailremote.UserUnitName)
}

func tailRemoteUnitContent(exePath string) string {
	return fmt.Sprintf(`[Unit]
Description=TailRemote Host (EasyTier Remote)
After=graphical-session.target

[Service]
Environment=DISPLAY=:0
Environment=XAUTHORITY=%%h/.Xauthority
Environment=WAYLAND_DISPLAY=wayland-0
ExecStart="%s" up --port 7442 --direct --no-serve
Restart=on-failure
RestartSec=3

[Install]
WantedBy=default.target
`, exePath)
}

// EnableTailRemote 写入并启用 TailRemote 用户服务（随登录启动）。
func EnableTailRemote(exePath string) error {
	path := tailRemoteUnitPath()
	if err := os.MkdirAll(filepath.Dir(path), 0o755); err != nil {
		return err
	}
	if err := os.WriteFile(path, []byte(tailRemoteUnitContent(exePath)), 0o644); err != nil {
		return fmt.Errorf("写入 TailRemote 用户服务失败：%w", err)
	}
	if out, err := runSystemctl("--user", "daemon-reload"); err != nil {
		return fmt.Errorf("systemctl --user daemon-reload 失败：%v: %s", err, strings.TrimSpace(string(out)))
	}
	if out, err := runSystemctl("--user", "enable", "--now", tailremote.UserUnitName); err != nil {
		return fmt.Errorf("启用 TailRemote 自启失败：%v: %s", err, strings.TrimSpace(string(out)))
	}
	return nil
}

// DisableTailRemote 停止并删除 TailRemote 用户服务。
func DisableTailRemote() error {
	_, _ = runSystemctl("--user", "disable", "--now", tailremote.UserUnitName)
	if err := os.Remove(tailRemoteUnitPath()); err != nil && !os.IsNotExist(err) {
		return err
	}
	_, _ = runSystemctl("--user", "daemon-reload")
	return nil
}

// TailRemoteEnabled 判断 TailRemote 用户服务是否已启用。
func TailRemoteEnabled() bool {
	if _, err := os.Stat(tailRemoteUnitPath()); err != nil {
		return false
	}
	ctx, cancel := context.WithTimeout(context.Background(), 10*time.Second)
	defer cancel()
	return exec.CommandContext(ctx, "systemctl", "--user", "is-enabled", "--quiet", tailremote.UserUnitName).Run() == nil
}
