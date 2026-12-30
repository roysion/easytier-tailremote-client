// etr-verify 用于校验授权码（管理员自测）。
package main

import (
	"flag"
	"fmt"
	"os"
	"time"

	"github.com/roysion/easytier-tailremote-client/internal/license"
)

func main() {
	file := flag.String("file", "", "授权码文件")
	code := flag.String("code", "", "授权码文本")
	hwid := flag.String("hwid", "", "硬件码（留空则不校验）")
	flag.Parse()

	c := *code
	if *file != "" {
		b, err := os.ReadFile(*file)
		if err != nil {
			fmt.Fprintln(os.Stderr, "读取失败：", err)
			os.Exit(1)
		}
		c = string(b)
	}
	p, err := license.Parse(c, time.Now(), *hwid)
	if err != nil {
		fmt.Fprintln(os.Stderr, "验证失败：", err)
		os.Exit(1)
	}
	fmt.Printf("验证通过\n机器：%s\n网络：%s\n到期：%s\n", p.Name, p.Network.NetworkName, p.ExpiresAt)
}
