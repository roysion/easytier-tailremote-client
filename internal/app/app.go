// Package app 是客户端核心：授权、配置、服务编排与状态汇总。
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
	"github.com/roysion/easytier-tailremote-client/internal/hwid"
	"github.com/roysion/easytier-tailremote-client/internal/license"
	"github.com/roysion/easytier-tailremote-client/internal/tailremote"
	"github.com/roysion/easytier-tailremote-client/internal/version"
)

// LicenseInfo 是界面展示的授权信息。
type LicenseInfo struct {
	Activated   bool   `json:"activated"`
	Name        string `json:"name,omitempty"`
	NetworkName string `json:"network_name,omitempty"`
	ExpiresAt   string `json:"expires_at,omitempty"`
	Error       string `json:"error,omitempty"`
}

// EasyTierInfo 是界面展示的 EasyTier 信息。
type EasyTierInfo struct {
	Running          bool             `json:"running"`
	Hostname         string           `json:"hostname,omitempty"`
	VirtualIP        string           `json:"virtual_ip,omitempty"`
	Version          string           `json:"version,omitempty"`
	Peers            []easytier.Peer  `json:"peers,omitempty"`
	ServiceInstalled bool             `json:"service_installed"`
	Error            string           `json:"error,omitempty"`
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
	Version   string         `json:"version"`
	Platform  string         `json:"platform"`
	HWID      string         `json:"hwid"`
	HWIDError string         `json:"hwid_error,omitempty"`
	Admin     bool           `json:"admin"`
	License   LicenseInfo    `json:"license"`
	EasyTier  EasyTierInfo   `json:"easytier"`
	TailRemote TailRemoteInfo `json:"tailremote"`
	Autostart AutostartInfo  `json:"autostart"`
}

// App 是客户端核心对象。
type App struct {
	DataDir string
	Store   *config.Store
	ET      *easytier.Manager
	TR      *tailremote.Manager
	HWID    string

	mu      sync.RWMutex
	license *license.Payload
	licErr  string
	hwidErr string

	statusMu    sync.Mutex
	statusAt    time.Time
	etStatus    easytier.Status
	trStatus    *tailremote.Status
	trStatusErr string
}

// New 加载本地配置与授权。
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
	a.HWID, err = hwid.Collect()
	if err != nil || a.HWID == "" {
		a.hwidErr = "无法生成硬件码：" + errString(err)
	}
	if store.Data.TailRemoteDirectPort == 0 {
		store.Data.TailRemoteDirectPort = 7444
	}
	if store.Data.License != "" {
		p, err := license.Parse(store.Data.License, time.Now(), a.HWID)
		if err != nil {
			a.licErr = err.Error()
		} else {
			a.license = p
			_ = a.applyLicense(p)
		}
	}
	return a, nil
}

func errString(err error) string {
	if err == nil {
		return ""
	}
	return err.Error()
}

// Activate 校验并保存授权码。
func (a *App) Activate(code string) error {
	code = license.Normalize(code)
	p, err := license.Parse(code, time.Now(), a.HWID)
	if err != nil {
		return err
	}
	a.mu.Lock()
	a.Store.Data.License = code
	a.license = p
	a.licErr = ""
	a.mu.Unlock()
	if err := a.applyLicense(p); err != nil {
		return err
	}
	return a.Store.Save()
}

// Deactivate 清除本地授权（不影响已安装的服务）。
func (a *App) Deactivate() error {
	a.mu.Lock()
	a.Store.Data.License = ""
	a.license = nil
	a.licErr = ""
	a.mu.Unlock()
	return a.Store.Save()
}

func (a *App) applyLicense(p *license.Payload) error {
	if p.Network == nil {
		return errors.New("授权码未包含 EasyTier 网络配置")
	}
	hostname, _ := os.Hostname()
	if err := a.ET.WriteConfig(p.Network, hostname); err != nil {
		return err
	}
	if p.Network.RPCPort > 0 {
		a.ET.RPCPort = p.Network.RPCPort
	}
	if p.TailRemote != nil && p.TailRemote.DirectPort > 0 {
		a.Store.Data.TailRemoteDirectPort = p.TailRemote.DirectPort
	}
	return nil
}

// State 汇总界面所需状态（状态查询有 2 秒缓存）。
func (a *App) State() State {
	a.mu.RLock()
	lic := a.license
	licErr := a.licErr
	a.mu.RUnlock()

	st := State{
		Version:   version.Version,
		Platform:  runtime.GOOS + "/" + runtime.GOARCH,
		HWID:      a.HWID,
		HWIDError: a.hwidErr,
		Admin:     elevate.IsElevated(),
	}
	if lic != nil {
		st.License = LicenseInfo{Activated: true, Name: lic.Name, ExpiresAt: lic.ExpiresAt}
		if lic.Network != nil {
			st.License.NetworkName = lic.Network.NetworkName
		}
	} else {
		st.License = LicenseInfo{Activated: false, Error: licErr}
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
	if a.license == nil {
		return errors.New("请先激活授权")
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

// StartTailRemote 启动 TailRemote 并开启直连模式。
func (a *App) StartTailRemote() error {
	if a.license == nil {
		return errors.New("请先激活授权")
	}
	if err := a.TR.EnsureRunning(); err != nil {
		return err
	}
	port := a.Store.Data.TailRemoteDirectPort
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
	a.Store.Data.AutoStartClient = client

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
	a.Store.Data.AutoStartTailRemote = tailremoteOn

	if easytierOn {
		if a.license == nil {
			return errors.New("请先激活授权")
		}
		err = a.installService()
	} else {
		err = a.removeService()
	}
	if err != nil {
		return err
	}
	a.Store.Data.AutoStartEasyTier = easytierOn
	return a.Store.Save()
}

func (a *App) installService() error {
	return elevate.RunAsAdmin(a.selfExe(), "--data-dir", a.DataDir, "--install-service")
}

func (a *App) removeService() error {
	return elevate.RunAsAdmin(a.selfExe(), "--data-dir", a.DataDir, "--remove-service")
}

// InstallService 由提权辅助进程调用：安装 EasyTier 开机服务。
func (a *App) InstallService() error {
	if a.license == nil {
		return errors.New("请先激活授权")
	}
	if err := a.applyLicense(a.license); err != nil {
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
	if a.license == nil {
		return
	}
	go func() {
		_ = a.StartTailRemote()
		if a.Store.Data.AutoStartEasyTier && autostart.ServiceInstalled() {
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
