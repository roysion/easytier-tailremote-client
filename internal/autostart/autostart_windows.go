//go:build windows

// Package autostart 管理 EasyTier 开机服务、TailRemote 与客户端自身的开机自启。
package autostart

import (
	"fmt"
	"os"
	"os/exec"
	"strings"

	"golang.org/x/sys/windows/registry"
)

const (
	taskName        = "EasyTierRemote-EasyTier"
	fwRuleEasyTier  = "EasyTierRemote-EasyTier"
	fwRuleTailRem   = "EasyTierRemote-TailRemote"
	runKeyPath      = `Software\Microsoft\Windows\CurrentVersion\Run`
	clientRunValue  = "EasyTierRemote"
	tailRemRunValue = "TailRemote"
)

// InstallService 创建 SYSTEM 计划任务并添加防火墙规则（需要管理员权限）。
func InstallService(corePath, configPath, tailRemotePath string) error {
	tr := fmt.Sprintf(`"%s" -c "%s"`, corePath, configPath)
	cmd := exec.Command("schtasks", "/Create", "/TN", taskName, "/TR", tr,
		"/SC", "ONSTART", "/RU", "SYSTEM", "/RL", "HIGHEST", "/F")
	if out, err := cmd.CombinedOutput(); err != nil {
		return fmt.Errorf("创建计划任务失败：%v: %s", err, strings.TrimSpace(string(out)))
	}
	if err := addFirewallRule(fwRuleEasyTier, corePath); err != nil {
		return err
	}
	if tailRemotePath != "" {
		_ = addFirewallRule(fwRuleTailRem, tailRemotePath)
	}
	return nil
}

// RemoveService 删除计划任务与防火墙规则（需要管理员权限）。
func RemoveService() error {
	if ServiceInstalled() {
		cmd := exec.Command("schtasks", "/Delete", "/TN", taskName, "/F")
		if out, err := cmd.CombinedOutput(); err != nil {
			return fmt.Errorf("删除计划任务失败：%v: %s", err, strings.TrimSpace(string(out)))
		}
	}
	_ = exec.Command("netsh", "advfirewall", "firewall", "delete", "rule", "name="+fwRuleEasyTier).Run()
	_ = exec.Command("netsh", "advfirewall", "firewall", "delete", "rule", "name="+fwRuleTailRem).Run()
	return nil
}

// ServiceInstalled 判断计划任务是否存在。
func ServiceInstalled() bool {
	return exec.Command("schtasks", "/Query", "/TN", taskName).Run() == nil
}

// StartService 启动计划任务（需要管理员权限）。
func StartService() error {
	cmd := exec.Command("schtasks", "/Run", "/TN", taskName)
	if out, err := cmd.CombinedOutput(); err != nil {
		return fmt.Errorf("启动 EasyTier 服务失败：%v: %s", err, strings.TrimSpace(string(out)))
	}
	return nil
}

// StopService 停止计划任务及其进程（需要管理员权限）。
func StopService() error {
	_ = exec.Command("schtasks", "/End", "/TN", taskName).Run()
	_ = exec.Command("taskkill", "/IM", "easytier-core.exe", "/F").Run()
	return nil
}

// RestartService 重启计划任务（需要管理员权限）。
func RestartService() error {
	_ = StopService()
	return StartService()
}

// EnableClient 设置客户端登录后自启。
func EnableClient() error {
	exe, err := os.Executable()
	if err != nil {
		return err
	}
	return setRunValue(clientRunValue, fmt.Sprintf(`"%s" --minimized`, exe))
}

// DisableClient 取消客户端登录后自启。
func DisableClient() error { return deleteRunValue(clientRunValue) }

// ClientEnabled 判断客户端是否已设置登录自启。
func ClientEnabled() bool {
	v, err := getRunValue(clientRunValue)
	return err == nil && v != ""
}

// EnableTailRemote 设置 TailRemote 登录后自启，并阻止其自动重新添加。
func EnableTailRemote(exePath string) error {
	if err := setRunValue(tailRemRunValue, fmt.Sprintf(`"%s" --tray`, exePath)); err != nil {
		return err
	}
	k, _, err := registry.CreateKey(registry.CURRENT_USER, `Software\TailRemote`, registry.SET_VALUE)
	if err == nil {
		_ = k.SetDWordValue("ConfiguredLoginItem", 1)
		k.Close()
	}
	return nil
}

// DisableTailRemote 取消 TailRemote 登录自启。
func DisableTailRemote() error { return deleteRunValue(tailRemRunValue) }

// TailRemoteEnabled 判断 TailRemote 是否已设置登录自启。
func TailRemoteEnabled() bool {
	v, err := getRunValue(tailRemRunValue)
	return err == nil && v != ""
}

func addFirewallRule(name, program string) error {
	_ = exec.Command("netsh", "advfirewall", "firewall", "delete", "rule", "name="+name).Run()
	cmd := exec.Command("netsh", "advfirewall", "firewall", "add", "rule",
		"name="+name, "dir=in", "action=allow", "program="+program, "enable=yes")
	if out, err := cmd.CombinedOutput(); err != nil {
		return fmt.Errorf("添加防火墙规则失败：%v: %s", err, strings.TrimSpace(string(out)))
	}
	return nil
}

func setRunValue(name, value string) error {
	k, _, err := registry.CreateKey(registry.CURRENT_USER, runKeyPath, registry.SET_VALUE)
	if err != nil {
		return err
	}
	defer k.Close()
	return k.SetStringValue(name, value)
}

func deleteRunValue(name string) error {
	k, err := registry.OpenKey(registry.CURRENT_USER, runKeyPath, registry.SET_VALUE)
	if err != nil {
		if err == registry.ErrNotExist {
			return nil
		}
		return err
	}
	defer k.Close()
	if err := k.DeleteValue(name); err != nil && err != registry.ErrNotExist {
		return err
	}
	return nil
}

func getRunValue(name string) (string, error) {
	k, err := registry.OpenKey(registry.CURRENT_USER, runKeyPath, registry.QUERY_VALUE)
	if err != nil {
		return "", err
	}
	defer k.Close()
	v, _, err := k.GetStringValue(name)
	return v, err
}
