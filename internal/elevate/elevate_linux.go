//go:build linux

// Package elevate 负责判断权限并以管理员身份启动辅助进程。
package elevate

import (
	"fmt"
	"os"
	"os/exec"
)

// IsElevated 判断当前进程是否以 root 运行。
func IsElevated() bool { return os.Geteuid() == 0 }

// RunAsAdmin 通过 pkexec 以 root 身份运行辅助进程并等待其结束。
func RunAsAdmin(exe string, args ...string) error {
	if _, err := exec.LookPath("pkexec"); err != nil {
		return fmt.Errorf("未找到 pkexec，请以 root 身份运行或安装 polkit：%w", err)
	}
	cmd := exec.Command("pkexec", append([]string{exe}, args...)...)
	out, err := cmd.CombinedOutput()
	if err != nil {
		return fmt.Errorf("pkexec 执行失败：%v: %s", err, out)
	}
	return nil
}
