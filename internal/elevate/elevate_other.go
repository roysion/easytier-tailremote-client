//go:build !windows && !linux

// Package elevate 为未正式支持的平台提供回退实现。
package elevate

import "os"

// IsElevated 判断当前进程是否以 root 运行。
func IsElevated() bool { return os.Geteuid() == 0 }

// RunAsAdmin 在不支持的平台上直接执行命令。
func RunAsAdmin(exe string, args ...string) error {
	return os.ErrInvalid
}
