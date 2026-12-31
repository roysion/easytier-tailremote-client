//go:build !windows && !linux

// Package autostart 为未正式支持的平台提供空实现。
package autostart

import "errors"

var errUnsupported = errors.New("当前平台不支持自启管理")

// InstallService 在未支持的平台上返回错误。
func InstallService(_, _, _ string) error { return errUnsupported }

// RemoveService 在未支持的平台上返回错误。
func RemoveService() error { return errUnsupported }

// ServiceInstalled 在未支持的平台上返回 false。
func ServiceInstalled() bool { return false }

// StartService 在未支持的平台上返回错误。
func StartService() error { return errUnsupported }

// StopService 在未支持的平台上返回错误。
func StopService() error { return errUnsupported }

// RestartService 在未支持的平台上返回错误。
func RestartService() error { return errUnsupported }

// EnableClient 在未支持的平台上返回错误。
func EnableClient() error { return errUnsupported }

// DisableClient 在未支持的平台上返回错误。
func DisableClient() error { return errUnsupported }

// ClientEnabled 在未支持的平台上返回 false。
func ClientEnabled() bool { return false }

// EnableTailRemote 在未支持的平台上返回错误。
func EnableTailRemote(_ string) error { return errUnsupported }

// DisableTailRemote 在未支持的平台上返回错误。
func DisableTailRemote() error { return errUnsupported }

// TailRemoteEnabled 在未支持的平台上返回 false。
func TailRemoteEnabled() bool { return false }
