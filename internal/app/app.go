// Package app 是客户端核心：本地配置、服务编排与状态汇总。
package app

import (
	"errors"
	"fmt"
	"os"
	"path/filepath"
	"runtime"
	"strings"
	"sync"
	"time"

	"github.com/roysion/easytier-tailremote-client/internal/autostart"
	"github.com/roysion/easytier-tailremote-client/internal/config"
	"github.com/roysion/easytier-tailremote-client/internal/easytier"
	"github.com/roysion/easytier-tailremote-client/internal/elevate"
	"github.com/roysion/easytier-tailremote-client/internal/tailremote"
	"github.com/roysion/easytier-tailremote-client/internal/version"
)

// NetworkInfo 是界面展示的 EasyTier 网络配置。
type NetworkInfo struct {
	Configured    bool           `json:"configured"`
	NetworkName   string         `json:"network_name,omitempty"`
	NetworkSecret string         `json:"network_secret,omitempty"`
	Peers         []string       `json:"peers,omitempty"`
	IPv4          string         `json:"ipv4,omitempty"`
	Hostname      string         `json:"hostname,omitempty"`
	Listeners     []string       `json:"listeners,omitempty"`
	RPCPort       int            `json:"rpc_port,omitempty"`
	Flags         map[string]any `json:"flags,omitempty"`
}

// EasyTierInfo 是界面展示的 EasyTier 信息。
type EasyTierInfo struct {
	Running          bool            `json:"running"`
	Hostname         string          `json:"hostname,omitempty"`
	VirtualIP        string          `json:"virtual_ip,omitempty"`
	Version          string          `json:"version,omitempty"`
	Peers            []easytier.Peer `json:"peers,omitempty"`
	ServiceInstalled bool            `json:"service_installed"`
	Error            string          `json:"error,omitempty"`
}

// TailRemoteInfo 是界面展示的 TailRemote 信息。
type TailRemoteInfo struct {
	Running       bool   `json:"running"`
	DirectEnabled bool   `json:"direct_enabled"`
	DirectPort    int    `json:"direct_port,omitempty"`
	URL           string `json:"url,omitempty"`
	Error         string `json:"error,omitempty"`
}

// AutostartInfo 是三个开机自启开关的实际状态。
type AutostartInfo struct {
	Client     bool `json:"client"`
	EasyTier   bool `json:"easytier"`
	TailRemote bool `json:"tailremote"`
}

// State 是 /api/state 的返回内容。
type State struct {
	Version    string         `json:"version"`
	Platform   string         `json:"platform"`
	Admin      bool           `json:"admin"`
	Network    NetworkInfo    `json:"network"`
	EasyTier   EasyTierInfo   `json:"easytier"`
	TailRemote TailRemoteInfo `json:"tailremote"`
	Autostart  AutostartInfo  `json:"autostart"`
}

// App 是客户端核心对象。
type App struct {
	DataDir string
	Store   *config.Store
	ET      *easytier.Manager
	TR      *tailremote.Manager

	mu sync.RWMutex

	statusMu    sync.Mutex
	statusAt    time.Time
	etStatus    easytier.Status
	trStatus    *tailremote.Status
	trStatusErr string
}

// New 加载本地配置。
func New(dataDir string) (*App, error) {
	store, err := config.Load(dataDir)
	if err != nil {
		return nil, err
	}
	a := &App{
		DataDir: dataDir,
		Store:   store,
		ET:      easytier.New(dataDir),
		TR:      tailremote.New(dataDir),
	}
	if store.Data.TailRemoteDirectPort == 0 {
		store.Data.TailRemoteDirectPort = 7444
	}
	if store.Data.Network != nil && store.Data.Network.Configured() {
		_ = a.applyNetwork(store.Data.Network)
	}
	return a, nil
}

func (a *App) applyNetwork(net *config.NetworkConfig) error {
	hostname, _ := os.Hostname()
	if err := a.ET.WriteConfig(net, hostname); err != nil {
		return err
	}
	if net.RPCPort > 0 {
		a.ET.RPCPort = net.RPCPort
	}
	return nil
}

// SetNetwork 保存本机 EasyTier 网络配置并生成 easytier.toml。
func (a *App) SetNetwork(net *config.NetworkConfig) error {
	if net == nil || strings.TrimSpace(net.NetworkName) == "" {
		return errors.New("网络名称不能为空")
	}
	a.mu.Lock()
	a.Store.Data.Network = net
	a.mu.Unlock()
	if err := a.applyNetwork(net); err != nil {
		return err
	}
	a.mu.Lock()
	defer a.mu.Unlock()
	return a.Store.Save()
}

// State 汇总界面所需状态（状态查询有 2 秒缓存）。
func (a *App) State() State {
	a.mu.RLock()
	net := a.Store.Data.Network
	a.mu.RUnlock()

	st := State{
		Version:  version.Version,
		Platform: runtime.GOOS + "/" + runtime.GOARCH,
		Admin:    elevate.IsElevated(),
	}
	if net != nil {
		st.Network = NetworkInfo{
			Configured:    net.Configured(),
			NetworkName:   net.NetworkName,
			NetworkSecret: net.NetworkSecret,
			Peers:         net.Peers,
			IPv4:          net.IPv4,
			Hostname:      net.Hostname,
			Listeners:     net.Listeners,
			RPCPort:       net.RPCPort,
			Flags:         net.Flags,
		}
	}

	et, tr, trErr := a.cachedStatus()
	st.EasyTier = EasyTierInfo{
		Running:          et.Running,
		Hostname:         et.Hostname,
		VirtualIP:        et.VirtualIP,
		Version:          et.Version,
		Peers:            et.Peers,
		ServiceInstalled: autostart.ServiceInstalled(),
		Error:            et.Error,
	}
	st.TailRemote = TailRemoteInfo{Running: tr != nil, Error: trErr}
	if tr != nil {
		st.TailRemote.DirectEnabled = tr.Direct.Enabled
		st.TailRemote.DirectPort = tr.Direct.Port
		st.TailRemote.URL = a.TR.URLFor(tr, easytier.StripCIDR(et.VirtualIP))
	}
	st.Autostart = AutostartInfo{
		Client:     autostart.ClientEnabled(),
		EasyTier:   autostart.ServiceInstalled(),
		TailRemote: autostart.TailRemoteEnabled(),
	}
	return st
}

func (a *App) cachedStatus() (easytier.Status, *tailremote.Status, string) {
	a.statusMu.Lock()
	defer a.statusMu.Unlock()
	if time.Since(a.statusAt) < 2*time.Second {
		return a.etStatus, a.trStatus, a.trStatusErr
	}
	a.etStatus = a.ET.Status()
	tr, err := a.TR.Status()
	a.trStatus = tr
	if err != nil {
		a.trStatusErr = "TailRemote 未运行"
	} else {
		a.trStatusErr = ""
	}
	a.statusAt = time.Now()
	return a.etStatus, a.trStatus, a.trStatusErr
}

func (a *App) selfExe() string {
	exe, err := os.Executable()
	if err != nil {
		return ""
	}
	return exe
}

// StartEasyTier 启动 EasyTier：已安装服务则通过服务启动，否则尝试直接启动子进程。
func (a *App) StartEasyTier() error {
	a.mu.RLock()
	net := a.Store.Data.Network
	a.mu.RUnlock()
	if net == nil || !net.Configured() {
		return errors.New("请先在“EasyTier 网络设置”中填写网络名称/密钥并保存")
	}
	if autostart.ServiceInstalled() {
		return elevate.RunAsAdmin(a.selfExe(), "--data-dir", a.DataDir, "--service-start")
	}
	if elevate.IsElevated() {
		return a.ET.Spawn()
	}
	return errors.New("EasyTier 需要管理员权限：请在“设置”中开启开机启动（安装服务），或以管理员身份运行本程序")
}

// StopEasyTier 停止 EasyTier。
func (a *App) StopEasyTier() error {
	if autostart.ServiceInstalled() {
		return elevate.RunAsAdmin(a.selfExe(), "--data-dir", a.DataDir, "--service-stop")
	}
	a.ET.Kill()
	return nil
}

// RestartEasyTier 重启 EasyTier（服务模式走提权辅助进程，便携模式直接重启子进程）。
func (a *App) RestartEasyTier() error {
	a.mu.RLock()
	net := a.Store.Data.Network
	a.mu.RUnlock()
	if net == nil || !net.Configured() {
		return errors.New("请先在“EasyTier 网络设置”中填写网络名称/密钥并保存")
	}
	if autostart.ServiceInstalled() {
		return elevate.RunAsAdmin(a.selfExe(), "--data-dir", a.DataDir, "--service-restart")
	}
	if elevate.IsElevated() {
		a.ET.Kill()
		time.Sleep(600 * time.Millisecond)
		return a.ET.Spawn()
	}
	return errors.New("EasyTier 需要管理员权限：请在“设置”中开启开机启动（安装服务），或以管理员身份运行本程序")
}

// RestartEasyTierService 由提权辅助进程调用：重启服务。
func (a *App) RestartEasyTierService() error {
	return autostart.RestartService()
}

// RotateTailRemoteToken 重置 TailRemote 直连 Token。
func (a *App) RotateTailRemoteToken() error {
	return a.TR.RotateToken()
}

// StartTailRemote 启动 TailRemote 并开启直连模式。
func (a *App) StartTailRemote() error {
	if err := a.TR.EnsureRunning(); err != nil {
		return err
	}
	a.mu.RLock()
	port := a.Store.Data.TailRemoteDirectPort
	a.mu.RUnlock()
	if port == 0 {
		port = 7444
	}
	return a.TR.EnableDirect(port)
}

// StopTailRemote 停止 TailRemote。
func (a *App) StopTailRemote() error {
	return a.TR.Stop()
}

// SetAutostart 设置三个开机自启开关。
func (a *App) SetAutostart(client, easytierOn, tailremoteOn bool) error {
	var err error
	if client {
		err = autostart.EnableClient()
	} else {
		err = autostart.DisableClient()
	}
	if err != nil {
		return err
	}
	a.mu.Lock()
	a.Store.Data.AutoStartClient = client
	a.mu.Unlock()

	if tailremoteOn {
		if a.TR.ExePath == "" {
			return errors.New("未找到 TailRemote 程序")
		}
		err = autostart.EnableTailRemote(a.TR.ExePath)
	} else {
		err = autostart.DisableTailRemote()
	}
	if err != nil {
		return err
	}
	a.mu.Lock()
	a.Store.Data.AutoStartTailRemote = tailremoteOn
	a.mu.Unlock()

	if easytierOn {
		a.mu.RLock()
		net := a.Store.Data.Network
		a.mu.RUnlock()
		if net == nil || !net.Configured() {
			return errors.New("请先在“EasyTier 网络设置”中填写网络名称/密钥")
		}
		err = a.installService()
	} else {
		err = a.removeService()
	}
	if err != nil {
		return err
	}
	a.mu.Lock()
	a.Store.Data.AutoStartEasyTier = easytierOn
	err = a.Store.Save()
	a.mu.Unlock()
	return err
}

func (a *App) installService() error {
	return elevate.RunAsAdmin(a.selfExe(), "--data-dir", a.DataDir, "--install-service")
}

func (a *App) removeService() error {
	return elevate.RunAsAdmin(a.selfExe(), "--data-dir", a.DataDir, "--remove-service")
}

// InstallService 由提权辅助进程调用：安装 EasyTier 开机服务。
func (a *App) InstallService() error {
	a.mu.RLock()
	net := a.Store.Data.Network
	a.mu.RUnlock()
	if net == nil || !net.Configured() {
		return errors.New("请先在“EasyTier 网络设置”中填写网络名称/密钥")
	}
	if err := a.applyNetwork(net); err != nil {
		return err
	}
	return autostart.InstallService(a.ET.CorePath, a.ET.ConfigPath, a.TR.ExePath)
}

// RemoveService 由提权辅助进程调用：卸载 EasyTier 开机服务。
func (a *App) RemoveService() error {
	return autostart.RemoveService()
}

// StartEasyTierService 由提权辅助进程调用：启动服务。
func (a *App) StartEasyTierService() error {
	return autostart.StartService()
}

// StopEasyTierService 由提权辅助进程调用：停止服务。
func (a *App) StopEasyTierService() error {
	return autostart.StopService()
}

// AutoStart 在客户端启动后自动拉起 TailRemote；EasyTier 由开机服务负责。
func (a *App) AutoStart() {
	go func() {
		_ = a.StartTailRemote()
		a.mu.RLock()
		auto := a.Store.Data.AutoStartEasyTier
		a.mu.RUnlock()
		if auto && autostart.ServiceInstalled() {
			if st := a.ET.Status(); !st.Running {
				_ = a.StartEasyTier()
			}
		}
	}()
}

// Logs 读取日志尾部。
func (a *App) Logs(name string, lines int) string {
	if lines <= 0 || lines > 2000 {
		lines = 200
	}
	b, err := os.ReadFile(filepath.Join(a.DataDir, "logs", name+".log"))
	if err != nil {
		return ""
	}
	parts := strings.Split(strings.TrimRight(string(b), "\n"), "\n")
	if len(parts) > lines {
		parts = parts[len(parts)-lines:]
	}
	return strings.Join(parts, "\n")
}

// Info 返回简要诊断信息。
func (a *App) Info() string {
	return fmt.Sprintf("EasyTierRemote %s (%s/%s) data=%s", version.Version, runtime.GOOS, runtime.GOARCH, a.DataDir)
}
