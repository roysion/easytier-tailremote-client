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
	"strings"
	"syscall"

	"github.com/roysion/easytier-tailremote-client/internal/app"
	"github.com/roysion/easytier-tailremote-client/internal/config"
	"github.com/roysion/easytier-tailremote-client/internal/logutil"
	"github.com/roysion/easytier-tailremote-client/internal/notify"
	"github.com/roysion/easytier-tailremote-client/internal/server"
	"github.com/roysion/easytier-tailremote-client/internal/version"
)

const lockAddr = "127.0.0.1:47821"

func main() {
	dataDir := flag.String("data-dir", "", "数据目录")
	noBrowser := flag.Bool("no-browser", false, "不自动打开浏览器")
	minimized := flag.Bool("minimized", false, "启动时不打开浏览器（用于开机自启）")
	port := flag.Int("port", 0, "本地管理端口（0=随机）")
	installService := flag.Bool("install-service", false, "安装 EasyTier 开机服务（需要管理员）")
	removeService := flag.Bool("remove-service", false, "卸载 EasyTier 开机服务（需要管理员）")
	serviceStart := flag.Bool("service-start", false, "启动 EasyTier 服务（需要管理员）")
	serviceStop := flag.Bool("service-stop", false, "停止 EasyTier 服务（需要管理员）")
	serviceRestart := flag.Bool("service-restart", false, "重启 EasyTier 服务（需要管理员）")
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
	logPath := filepath.Join(dir, "logs", "client.log")
	logutil.Rotate(logPath, 5<<20)
	if logFile, err := os.OpenFile(logPath, os.O_CREATE|os.O_APPEND|os.O_WRONLY, 0o644); err == nil {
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
	case *serviceRestart:
		if err := a.RestartEasyTierService(); err != nil {
			log.Printf("重启服务失败：%v", err)
			notify.Error("重启 EasyTier 服务失败：" + err.Error())
			os.Exit(1)
		}
		return
	}

	// 单实例：固定本地端口作为锁，避免重复启动多个管理界面
	lock, err := net.Listen("tcp", lockAddr)
	if err != nil {
		if url := readUIURL(dir); url != "" {
			openBrowser(url)
		} else {
			notify.Info("EasyTier Remote 已在运行")
		}
		return
	}
	defer lock.Close()

	srv := server.New(a)
	ln, err := net.Listen("tcp", fmt.Sprintf("127.0.0.1:%d", *port))
	if err != nil {
		notify.Error("无法启动本地管理端口：" + err.Error())
		os.Exit(1)
	}
	// 首次打开使用一次性 token；ui.url 保存可重复打开的会话 token，供重复启动时唤起界面
	initialURL := fmt.Sprintf("http://%s/?token=%s", ln.Addr().String(), srv.URLToken)
	reopenURL := fmt.Sprintf("http://%s/?token=%s", ln.Addr().String(), srv.Token)
	uiURLPath := filepath.Join(dir, "ui.url")
	_ = os.WriteFile(uiURLPath, []byte(reopenURL+"\n"), 0o600)
	defer os.Remove(uiURLPath)

	httpSrv := &http.Server{Handler: srv.Handler()}
	go func() {
		if err := httpSrv.Serve(ln); err != nil && err != http.ErrServerClosed {
			log.Printf("管理界面服务异常：%v", err)
		}
	}()

	if !*noBrowser && !*minimized {
		openBrowser(initialURL)
	}
	a.AutoStart()
	log.Printf("管理界面：%s", reopenURL)
	fmt.Println("管理界面：", reopenURL)

	sig := make(chan os.Signal, 1)
	signal.Notify(sig, os.Interrupt, syscall.SIGTERM)
	<-sig
	_ = httpSrv.Close()
	log.Printf("退出")
}

func readUIURL(dir string) string {
	b, err := os.ReadFile(filepath.Join(dir, "ui.url"))
	if err != nil {
		return ""
	}
	return strings.TrimSpace(string(b))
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
