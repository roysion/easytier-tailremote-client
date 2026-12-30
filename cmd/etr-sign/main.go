// etr-sign 是授权签发工具，由私有仓库的 GitHub Actions 调用。
package main

import (
	"crypto/ed25519"
	"encoding/base64"
	"flag"
	"fmt"
	"os"
	"strings"
	"time"

	"github.com/roysion/easytier-tailremote-client/internal/license"
)

func main() {
	hwid := flag.String("hwid", "", "硬件码/申请码（必填）")
	name := flag.String("name", "", "机器备注名")
	expires := flag.String("expires", "", "到期时间：YYYY-MM-DD 或 RFC3339；留空=永久")
	networkName := flag.String("network-name", "", "EasyTier 网络名（必填）")
	networkSecret := flag.String("network-secret", "", "EasyTier 网络密钥")
	peers := flag.String("peers", "", "对端地址，逗号分隔")
	ipv4 := flag.String("ipv4", "", "虚拟 IPv4，留空=DHCP")
	hostname := flag.String("hostname", "", "虚拟网络主机名，留空=系统主机名")
	listeners := flag.String("listeners", "", "监听地址，逗号分隔")
	rpcPort := flag.Int("rpc-port", 15888, "EasyTier RPC 端口")
	directPort := flag.Int("direct-port", 7444, "TailRemote 直连端口")
	out := flag.String("out", "", "输出文件（默认 stdout）")
	key := flag.String("key", "", "私钥 base64 seed（默认读取 LICENSE_SIGNING_KEY 环境变量）")
	flag.Parse()

	if strings.TrimSpace(*hwid) == "" || strings.TrimSpace(*networkName) == "" {
		fail("-hwid 和 -network-name 为必填")
	}
	privStr := strings.TrimSpace(*key)
	if privStr == "" {
		privStr = strings.TrimSpace(os.Getenv("LICENSE_SIGNING_KEY"))
	}
	if privStr == "" {
		fail("缺少私钥：请通过 -key 或 LICENSE_SIGNING_KEY 提供")
	}
	seed, err := base64.StdEncoding.DecodeString(privStr)
	if err != nil || len(seed) != ed25519.SeedSize {
		fail("私钥格式错误（应为 32 字节 seed 的 base64）")
	}

	expiresAt := ""
	if strings.TrimSpace(*expires) != "" {
		t, err := parseTime(*expires)
		if err != nil {
			fail("到期时间格式错误：" + err.Error())
		}
		expiresAt = t.UTC().Format(time.RFC3339)
	}

	p := license.Payload{
		Version:   1,
		HWID:      strings.ToUpper(strings.TrimSpace(*hwid)),
		Name:      strings.TrimSpace(*name),
		IssuedAt:  time.Now().UTC().Format(time.RFC3339),
		ExpiresAt: expiresAt,
		Network: &license.NetworkConfig{
			NetworkName:   strings.TrimSpace(*networkName),
			NetworkSecret: *networkSecret,
			Peers:         splitList(*peers),
			IPv4:          strings.TrimSpace(*ipv4),
			Hostname:      strings.TrimSpace(*hostname),
			Listeners:     splitList(*listeners),
			RPCPort:       *rpcPort,
		},
		TailRemote: &license.TailRemoteConfig{DirectPort: *directPort},
	}
	code, err := license.Sign(p, ed25519.NewKeyFromSeed(seed))
	if err != nil {
		fail(err.Error())
	}
	if *out != "" {
		if err := os.WriteFile(*out, []byte(code+"\n"), 0o600); err != nil {
			fail(err.Error())
		}
		fmt.Println("已写入", *out)
		return
	}
	fmt.Println(code)
}

func splitList(s string) []string {
	var out []string
	for _, part := range strings.Split(s, ",") {
		if v := strings.TrimSpace(part); v != "" {
			out = append(out, v)
		}
	}
	return out
}

func parseTime(s string) (time.Time, error) {
	s = strings.TrimSpace(s)
	if t, err := time.Parse(time.RFC3339, s); err == nil {
		return t, nil
	}
	if t, err := time.ParseInLocation("2006-01-02", s, time.Local); err == nil {
		return t.Add(24*time.Hour - time.Second), nil
	}
	return time.Time{}, fmt.Errorf("无法解析 %q", s)
}

func fail(msg string) {
	fmt.Fprintln(os.Stderr, "错误："+msg)
	os.Exit(1)
}
