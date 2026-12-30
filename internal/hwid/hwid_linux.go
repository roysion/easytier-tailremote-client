//go:build linux

package hwid

import (
	"fmt"
	"os"
	"strings"
)

// Collect 读取 machine-id、DMI 信息与 CPU 型号生成硬件码。
// 不读取仅 root 可读的 product_uuid，保证普通用户界面与 root 服务算出的硬件码一致。
func Collect() (string, error) {
	var parts []string
	add := func(label, path string) {
		b, err := os.ReadFile(path)
		if err != nil {
			return
		}
		s := strings.TrimSpace(string(b))
		if s != "" {
			parts = append(parts, label+"="+s)
		}
	}
	add("machine-id", "/etc/machine-id")
	add("dbus-machine-id", "/var/lib/dbus/machine-id")
	add("product-name", "/sys/class/dmi/id/product_name")
	add("board-name", "/sys/class/dmi/id/board_name")
	add("sys-vendor", "/sys/class/dmi/id/sys_vendor")

	if b, err := os.ReadFile("/proc/cpuinfo"); err == nil {
		for _, line := range strings.Split(string(b), "\n") {
			if strings.HasPrefix(line, "model name") || strings.HasPrefix(line, "Hardware") || strings.HasPrefix(line, "cpu model") {
				if i := strings.Index(line, ":"); i >= 0 {
					if v := strings.TrimSpace(line[i+1:]); v != "" {
						parts = append(parts, "cpu="+v)
						break
					}
				}
			}
		}
	}

	if len(parts) == 0 {
		return "", fmt.Errorf("无法读取硬件信息")
	}
	return Format(parts...), nil
}
