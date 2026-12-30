//go:build windows

// Package elevate 负责判断权限并以管理员身份启动辅助进程。
package elevate

import (
	"strings"

	"golang.org/x/sys/windows"
)

// IsElevated 判断当前进程是否以管理员权限运行。
func IsElevated() bool {
	return windows.GetCurrentProcessToken().IsElevated()
}

// RunAsAdmin 通过 UAC 以管理员身份启动进程（不等待）。
func RunAsAdmin(exe string, args ...string) error {
	verb, err := windows.UTF16PtrFromString("runas")
	if err != nil {
		return err
	}
	file, err := windows.UTF16PtrFromString(exe)
	if err != nil {
		return err
	}
	argStr, err := windows.UTF16PtrFromString(quoteArgs(args))
	if err != nil {
		return err
	}
	return windows.ShellExecute(0, verb, file, argStr, nil, windows.SW_SHOWNORMAL)
}

func quoteArgs(args []string) string {
	var b strings.Builder
	for i, a := range args {
		if i > 0 {
			b.WriteByte(' ')
		}
		if a == "" || strings.ContainsAny(a, " \t\"") {
			b.WriteByte('"')
			b.WriteString(strings.ReplaceAll(a, `"`, `\"`))
			b.WriteByte('"')
		} else {
			b.WriteString(a)
		}
	}
	return b.String()
}
