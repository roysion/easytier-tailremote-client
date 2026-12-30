//go:build windows

package hwid

import (
	"fmt"
	"strings"

	"golang.org/x/sys/windows"
	"golang.org/x/sys/windows/registry"
)

// Collect 读取 Windows 注册表与系统卷序列号生成硬件码。
// 只使用普通用户可读的标识，保证界面进程与 SYSTEM 服务算出的硬件码一致。
func Collect() (string, error) {
	var parts []string

	if k, err := registry.OpenKey(registry.LOCAL_MACHINE, `SOFTWARE\Microsoft\Cryptography`, registry.QUERY_VALUE); err == nil {
		if v, _, err := k.GetStringValue("MachineGuid"); err == nil && v != "" {
			parts = append(parts, "machine-guid="+strings.TrimSpace(v))
		}
		k.Close()
	}

	if k, err := registry.OpenKey(registry.LOCAL_MACHINE, `HARDWARE\DESCRIPTION\System\BIOS`, registry.QUERY_VALUE); err == nil {
		for _, name := range []string{
			"SystemManufacturer", "SystemProductName",
			"BaseBoardManufacturer", "BaseBoardProduct",
			"BIOSReleaseDate",
		} {
			if v, _, err := k.GetStringValue(name); err == nil && v != "" {
				parts = append(parts, name+"="+strings.TrimSpace(v))
			}
		}
		k.Close()
	}

	if k, err := registry.OpenKey(registry.LOCAL_MACHINE, `HARDWARE\DESCRIPTION\System\CentralProcessor\0`, registry.QUERY_VALUE); err == nil {
		if v, _, err := k.GetStringValue("ProcessorNameString"); err == nil && v != "" {
			parts = append(parts, "cpu="+strings.TrimSpace(v))
		}
		k.Close()
	}

	if serial, err := systemVolumeSerial(); err == nil {
		parts = append(parts, fmt.Sprintf("volume-serial=%08X", serial))
	}

	if len(parts) < 2 {
		return "", fmt.Errorf("硬件信息不足，无法生成硬件码")
	}
	return Format(parts...), nil
}

func systemVolumeSerial() (uint32, error) {
	root, err := windows.UTF16PtrFromString(`C:\`)
	if err != nil {
		return 0, err
	}
	var serial, maxComponentLength, flags uint32
	var fsName [64]uint16
	if err := windows.GetVolumeInformation(root, nil, 0, &serial, &maxComponentLength, &flags, &fsName[0], uint32(len(fsName))); err != nil {
		return 0, err
	}
	return serial, nil
}
