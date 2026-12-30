//go:build windows

// Package notify 提供简单的用户提示。
package notify

import (
	"unsafe"

	"golang.org/x/sys/windows"
)

var (
	user32         = windows.NewLazySystemDLL("user32.dll")
	procMessageBox = user32.NewProc("MessageBoxW")
)

// Error 显示错误对话框。
func Error(msg string) { messageBox(msg, 0x10) }

// Info 显示信息对话框。
func Info(msg string) { messageBox(msg, 0x40) }

func messageBox(msg string, flags uintptr) {
	title, _ := windows.UTF16PtrFromString("EasyTier Remote")
	text, _ := windows.UTF16PtrFromString(msg)
	procMessageBox.Call(0, uintptr(unsafe.Pointer(text)), uintptr(unsafe.Pointer(title)), flags)
}
