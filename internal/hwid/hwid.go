// Package hwid 采集本机硬件标识并生成展示用硬件码（申请码）。
package hwid

import (
	"crypto/sha256"
	"encoding/base32"
	"strings"
)

// Format 将若干硬件标识归一化后哈希，生成形如 ETR1-XXXXXX-XXXXXX-XXXXXX-XXXXXX-XX 的硬件码。
func Format(parts ...string) string {
	h := sha256.New()
	for _, p := range parts {
		h.Write([]byte(strings.TrimSpace(p)))
		h.Write([]byte{0})
	}
	sum := h.Sum(nil)[:16]
	enc := base32.StdEncoding.WithPadding(base32.NoPadding).EncodeToString(sum)
	// 16 字节 = 128 bit = 26 个 Base32 字符，按 6-6-6-6-2 分组
	return "ETR1-" + enc[0:6] + "-" + enc[6:12] + "-" + enc[12:18] + "-" + enc[18:24] + "-" + enc[24:]
}
