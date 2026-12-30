//go:build !windows

// Package notify 提供简单的用户提示。
package notify

import "fmt"

// Error 输出错误信息。
func Error(msg string) { fmt.Fprintln(stderr(), "错误: "+msg) }

// Info 输出信息。
func Info(msg string) { fmt.Fprintln(stderr(), msg) }
