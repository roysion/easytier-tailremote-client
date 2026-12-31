// Package logutil 提供简单的日志轮转。
package logutil

import "os"

// Rotate 在日志文件超过 maxBytes 时，将其重命名为 path+".1"（旧的 .1 被覆盖）。
func Rotate(path string, maxBytes int64) {
	info, err := os.Stat(path)
	if err != nil || info.Size() < maxBytes {
		return
	}
	_ = os.Remove(path + ".1")
	_ = os.Rename(path, path+".1")
}
