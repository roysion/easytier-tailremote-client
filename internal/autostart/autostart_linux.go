//go:build linux

// Package autostart 管理 EasyTier 开机服务、TailRemote 与客户端自身的开机自启。
package autostart

import (
	"fmt"
	"os"
	"os/exec"
	"path/filepath"
	"strings"
)

const (
	unitPath = "/etc/systemd/system/easytier-remote.service"
	unitName = "easytier-remote.service"
)

// InstallService 写入 systemd 服务并启用（需要 root 权限）。
func InstallService(corePath, configPath, _ string) error {
	unit := fmt.Sprintf(`[Unit]
Description=EasyTier (EasyTierRemote)
After=network-online.target
Wants=network-online.target

[Service]
Type=simple
ExecStart=%s -c %s
Restart=on-failure
RestartSec=5

[Install]
WantedBy=multi-user.target
`, corePath, configPath)
	if err := os.WriteFile(unitPath, []byte(unit), 0o644); err != nil {
		return fmt.Errorf("写入 systemd 服务失败：%w", err)
	}
	if out, err := exec.Command("systemctl", "daemon-reload").CombinedOutput(); err != nil {
		return fmt.Errorf("systemctl daemon-reload 失败：%v: %s", err, out)
	}
	if out, err := exec.Command("systemctl", "enable", "--now", unitName).CombinedOutput(); err != nil {
		return fmt.Errorf("启用 EasyTier 服务失败：%v: %s", err, out)
	}
	return nil
}

// RemoveService 停止并删除 systemd 服务（需要 root 权限）。
func RemoveService() error {
	_ = exec.Command("systemctl", "disable", "--now", unitName).Run()
	if err := os.Remove(unitPath); err != nil && !os.IsNotExist(err) {
		return err
	}
	_ = exec.Command("systemctl", "daemon-reload").Run()
	return nil
}

// ServiceInstalled 判断 systemd 服务文件是否存在。
func ServiceInstalled() bool {
	_, err := os.Stat(unitPath)
	return err == nil
}

// StartService 启动 EasyTier 服务（需要 root 权限）。
func StartService() error {
	out, err := exec.Command("systemctl", "start", unitName).CombinedOutput()
	if err != nil {
		return fmt.Errorf("启动 EasyTier 服务失败：%v: %s", err, out)
	}
	return nil
}

// StopService 停止 EasyTier 服务（需要 root 权限）。
func StopService() error {
	out, err := exec.Command("systemctl", "stop", unitName).CombinedOutput()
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

func tailRemoteUnit() string {
	for _, unit := range []string{"tailremote-x11.service", "tailremote-host.service"} {
		if exec.Command("systemctl", "--user", "cat", unit).Run() == nil {
			return unit
		}
	}
	return "tailremote-host.service"
}

// EnableTailRemote 启用 TailRemote 用户服务。
func EnableTailRemote(_ string) error {
	out, err := exec.Command("systemctl", "--user", "enable", tailRemoteUnit()).CombinedOutput()
	if err != nil {
		return fmt.Errorf("启用 TailRemote 自启失败：%v: %s", err, strings.TrimSpace(string(out)))
	}
	return nil
}

// DisableTailRemote 禁用 TailRemote 用户服务。
func DisableTailRemote() error {
	for _, unit := range []string{"tailremote-x11.service", "tailremote-host.service"} {
		_ = exec.Command("systemctl", "--user", "disable", unit).Run()
	}
	return nil
}

// TailRemoteEnabled 判断 TailRemote 用户服务是否已启用。
func TailRemoteEnabled() bool {
	for _, unit := range []string{"tailremote-x11.service", "tailremote-host.service"} {
		if exec.Command("systemctl", "--user", "is-enabled", unit).Run() == nil {
			return true
		}
	}
	return false
}
