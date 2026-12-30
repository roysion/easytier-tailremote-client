//go:build !windows && !linux

package hwid

import (
	"os"
	"runtime"
)

// Collect 为未正式支持的平台提供开发用回退实现。
func Collect() (string, error) {
	h, _ := os.Hostname()
	return Format("host="+h, "os="+runtime.GOOS, "arch="+runtime.GOARCH), nil
}
