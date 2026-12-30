// EasyTier Remote 客户端入口。
package main

import (
	"flag"
	"fmt"
	"log"
	"net"
	"net/http"
	"os"
	"os/exec"
	"os/signal"
	"path/filepath"
	"runtime"
	"syscall"

	"github.com/roysion/easytier-tailremote-client/internal/app"
	"github.com/roysion/easytier-tailremote-client/internal/config"
	"github.com/roysion/easytier-tailremote-client/internal/notify"
	"github.com/roysion/easytier-tailremote-client/internal/server"
	"github.com/roysion/easytier-tailremote-client/internal/version"
)

func main() {
	dataDir := flag.String("data-dir", "", "数据目录")
	noBrowser := flag.Bool("no-browser", false, "不自动打开浏览器")
	minimized := flag.Bool("minimized", false, "启动时不打开浏览器（用于开机自启）")
	port := flag.Int("port", 0, "本地管理端口（0=随机）")
	installService := flag.Bool("install-service", false, "安装 EasyTier 开机服务（需要管理员）")
	removeService := flag.Bool("remove-service", false, "卸载 EasyTier 开机服务（需要管理员）")
	serviceStart := flag.Bool("service-start", false, "启动 EasyTier 服务（需要管理员）")
	serviceStop := flag.Bool("service-stop", false, "停止 EasyTier 服务（需要管理员）")
	showVersion := flag.Bool("version", false, "显示版本")
	flag.Parse()

	if *showVersion {
		fmt.Println(version.Version)
		return
	}

	dir := *dataDir
	if dir == "" {
		dir = config.DefaultDataDir()
	}
	if err := os.MkdirAll(filepath.Join(dir, "logs"), 0o755); err != nil {
		notify.Error("无法创建数据目录：" + err.Error())
		os.Exit(1)
	}
	if logFile, err := os.OpenFile(filepath.Join(dir, "logs", "client.log"), os.O_CREATE|os.O_APPEND|os.O_WRONLY, 0o644); err == nil {
		defer logFile.Close()
		log.SetOutput(logFile)
	}
	log.Printf("启动 EasyTier Remote %s", version.Version)

	a, err := app.New(dir)
	if err != nil {
		log.Printf("初始化失败：%v", err)
		notify.Error("初始化失败：" + err.Error())
		os.Exit(1)
	}

	switch {
	case *installService:
		if err := a.InstallService(); err != nil {
			log.Printf("安装服务失败：%v", err)
			notify.Error("安装 EasyTier 开机服务失败：" + err.Error())
			os.Exit(1)
		}
		return
	case *removeService:
		if err := a.RemoveService(); err != nil {
			log.Printf("卸载服务失败：%v", err)
			notify.Error("卸载 EasyTier 开机服务失败：" + err.Error())
			os.Exit(1)
		}
		return
	case *serviceStart:
		if err := a.StartEasyTierService(); err != nil {
			log.Printf("启动服务失败：%v", err)
			notify.Error("启动 EasyTier 服务失败：" + err.Error())
			os.Exit(1)
		}
		return
	case *serviceStop:
		if err := a.StopEasyTierService(); err != nil {
			log.Printf("停止服务失败：%v", err)
			notify.Error("停止 EasyTier 服务失败：" + err.Error())
			os.Exit(1)
		}
		return
	}

	srv := server.New(a)
	ln, err := net.Listen("tcp", fmt.Sprintf("127.0.0.1:%d", *port))
	if err != nil {
		notify.Error("无法启动本地管理端口：" + err.Error())
		os.Exit(1)
	}
	url := fmt.Sprintf("http://%s/?token=%s", ln.Addr().String(), srv.Token)
	httpSrv := &http.Server{Handler: srv.Handler()}
	go func() {
		if err := httpSrv.Serve(ln); err != nil && err != http.ErrServerClosed {
			log.Printf("管理界面服务异常：%v", err)
		}
	}()

	if !*noBrowser && !*minimized {
		openBrowser(url)
	}
	a.AutoStart()
	log.Printf("管理界面：%s", url)
	fmt.Println("管理界面：", url)

	sig := make(chan os.Signal, 1)
	signal.Notify(sig, os.Interrupt, syscall.SIGTERM)
	<-sig
	_ = httpSrv.Close()
	log.Printf("退出")
}

func openBrowser(url string) {
	var cmd *exec.Cmd
	switch runtime.GOOS {
	case "windows":
		cmd = exec.Command("rundll32", "url.dll,FileProtocolHandler", url)
	case "darwin":
		cmd = exec.Command("open", url)
	default:
		cmd = exec.Command("xdg-open", url)
	}
	if err := cmd.Start(); err != nil {
		log.Printf("打开浏览器失败：%v", err)
	}
}
