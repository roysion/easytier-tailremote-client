// Package tailremote 负责定位、启动 TailRemote 主机并读取其本地状态。
package tailremote

import (
	"context"
	"encoding/json"
	"fmt"
	"io"
	"net/http"
	"net/url"
	"os"
	"os/exec"
	"path/filepath"
	"runtime"
	"strconv"
	"strings"
	"sync"
	"time"
)

// UserUnitName 是 Linux 下 TailRemote 用户服务的名称。
const UserUnitName = "easytier-remote-tailremote.service"

// Status 是 TailRemote 运行状态（Linux 来自本地 /api/status，Windows 来自 `TailRemote.exe status`）。
type Status struct {
	URL          string `json:"url"`
	NetworkError string `json:"networkError"`
	Connections  int    `json:"connections"`
	Direct       struct {
		Enabled bool     `json:"enabled"`
		Port    int      `json:"port"`
		Token   string   `json:"token"`
		URLs    []string `json:"urls"`
	} `json:"direct"`
}

// Manager 管理 TailRemote 主机。
type Manager struct {
	DataDir    string
	ExePath    string
	HostPort   int
	DirectPort int

	mu  sync.Mutex
	pid int // Linux 下通过 up 回退启动的进程 PID
}

// New 创建 TailRemote 管理器。
func New(dataDir string) *Manager {
	hostPort := 7442
	if runtime.GOOS == "windows" {
		// Windows 版 TailRemote 本地管理端口为 17581（需要本地 Key 才能访问 API）
		hostPort = 17581
	}
	return &Manager{
		DataDir:    dataDir,
		ExePath:    findExe(),
		HostPort:   hostPort,
		DirectPort: 7444,
	}
}

func findExe() string {
	name := "tailremote"
	if runtime.GOOS == "windows" {
		name = "TailRemote.exe"
	}
	if self, err := os.Executable(); err == nil {
		dir := filepath.Dir(self)
		for _, cand := range []string{
			filepath.Join(dir, name),
			filepath.Join(dir, "TailRemote", name),
		} {
			if _, err := os.Stat(cand); err == nil {
				return cand
			}
		}
	}
	if cand, err := exec.LookPath(name); err == nil {
		return cand
	}
	return ""
}

// Status 查询本机 TailRemote 主机的状态。
func (m *Manager) Status() (*Status, error) {
	if runtime.GOOS == "windows" {
		return m.statusFromCLI()
	}
	return m.statusFromHTTP()
}

func (m *Manager) statusFromHTTP() (*Status, error) {
	client := &http.Client{Timeout: 1500 * time.Millisecond}
	resp, err := client.Get(fmt.Sprintf("http://127.0.0.1:%d/api/status", m.HostPort))
	if err != nil {
		return nil, err
	}
	defer resp.Body.Close()
	if resp.StatusCode != http.StatusOK {
		return nil, fmt.Errorf("TailRemote 返回 HTTP %d", resp.StatusCode)
	}
	body, err := io.ReadAll(io.LimitReader(resp.Body, 1<<20))
	if err != nil {
		return nil, err
	}
	var st Status
	if err := json.Unmarshal(body, &st); err != nil {
		return nil, fmt.Errorf("解析 TailRemote 状态失败：%w", err)
	}
	return &st, nil
}

// statusFromCLI 解析 `TailRemote.exe status` 的 Key: Value 输出。
// Windows 版本地 API 需要本地 Key，走 CLI 更稳妥；带超时避免卡死。
func (m *Manager) statusFromCLI() (*Status, error) {
	if m.ExePath == "" {
		return nil, fmt.Errorf("未找到 TailRemote 程序")
	}
	ctx, cancel := context.WithTimeout(context.Background(), 5*time.Second)
	defer cancel()
	out, err := exec.CommandContext(ctx, m.ExePath, "status").Output()
	if err != nil {
		return nil, fmt.Errorf("TailRemote 未运行")
	}
	text := string(out)
	if !strings.Contains(text, "Status:") || !strings.Contains(text, "Running") {
		return nil, fmt.Errorf("TailRemote 未运行")
	}
	st := &Status{}
	for _, raw := range strings.Split(text, "\n") {
		line := strings.TrimSpace(raw)
		switch {
		case strings.HasPrefix(line, "URL:"):
			st.URL = strings.TrimSpace(strings.TrimPrefix(line, "URL:"))
		case strings.HasPrefix(line, "Direct:"):
			rest := strings.TrimSpace(strings.TrimPrefix(line, "Direct:"))
			if strings.HasPrefix(rest, "enabled") {
				st.Direct.Enabled = true
				if i := strings.Index(rest, "port "); i >= 0 {
					_, _ = fmt.Sscanf(rest[i+5:], "%d", &st.Direct.Port)
				}
			}
		case strings.HasPrefix(line, "- http://"):
			st.Direct.URLs = append(st.Direct.URLs, strings.TrimPrefix(line, "- "))
		}
	}
	if len(st.Direct.URLs) > 0 && st.Direct.Token == "" {
		st.Direct.Token = tokenFromURL(st.Direct.URLs[0])
	}
	return st, nil
}

func tokenFromURL(s string) string {
	u, err := url.Parse(s)
	if err != nil {
		return ""
	}
	if t := u.Query().Get("token"); t != "" {
		return t
	}
	if strings.HasPrefix(u.Path, "/t/") {
		return strings.TrimPrefix(u.Path, "/t/")
	}
	return ""
}

func userUnitPath() string {
	home, err := os.UserHomeDir()
	if err != nil {
		home = "."
	}
	return filepath.Join(home, ".config", "systemd", "user", UserUnitName)
}

func (m *Manager) unitInstalled() bool {
	_, err := os.Stat(userUnitPath())
	return err == nil
}

func (m *Manager) systemctlUser(args ...string) ([]byte, error) {
	ctx, cancel := context.WithTimeout(context.Background(), 20*time.Second)
	defer cancel()
	full := append([]string{"--user"}, args...)
	return exec.CommandContext(ctx, "systemctl", full...).CombinedOutput()
}

// EnsureRunning 确保 TailRemote 主机在运行。
func (m *Manager) EnsureRunning() error {
	if m.ExePath == "" {
		return fmt.Errorf("未找到 TailRemote 程序（%s）", m.exeName())
	}
	if _, err := m.Status(); err == nil {
		return nil
	}
	var err error
	if runtime.GOOS == "windows" {
		err = m.launchWindows()
	} else {
		err = m.startLinux()
	}
	if err != nil {
		return err
	}
	deadline := time.Now().Add(15 * time.Second)
	for time.Now().Before(deadline) {
		if _, e := m.Status(); e == nil {
			return nil
		}
		time.Sleep(500 * time.Millisecond)
	}
	return fmt.Errorf("TailRemote 启动超时，请查看日志或手动运行 %s status", m.ExePath)
}

func (m *Manager) exeName() string {
	if runtime.GOOS == "windows" {
		return "TailRemote.exe"
	}
	return "tailremote"
}

func (m *Manager) launchWindows() error {
	cmd := exec.Command(m.ExePath, "--tray")
	cmd.SysProcAttr = detachedAttr()
	if err := cmd.Start(); err != nil {
		return fmt.Errorf("启动 TailRemote 失败：%w", err)
	}
	go func() { _ = cmd.Wait() }()
	return nil
}

func (m *Manager) startLinux() error {
	// 优先使用本客户端安装的用户服务；失败则回退到 CLI
	if m.unitInstalled() {
		if _, err := m.systemctlUser("start", UserUnitName); err == nil {
			return nil
		}
	}

	ctx, cancel := context.WithTimeout(context.Background(), 20*time.Second)
	defer cancel()
	out, err := exec.CommandContext(ctx, m.ExePath, "start").CombinedOutput()
	if err != nil {
		// 没有安装 systemd 用户服务时，回退到前台 up 模式，并记录 PID 以便停止
		cmd := exec.Command(m.ExePath, "up", "--port", strconv.Itoa(m.HostPort), "--direct", "--no-serve")
		cmd.Env = os.Environ()
		cmd.SysProcAttr = detachedAttr()
		if e := cmd.Start(); e == nil {
			m.mu.Lock()
			m.pid = cmd.Process.Pid
			m.mu.Unlock()
			go func() { _ = cmd.Wait() }()
			return nil
		}
		return fmt.Errorf("启动 TailRemote 失败：%v: %s", err, strings.TrimSpace(string(out)))
	}
	return nil
}

// EnableDirect 开启 TailRemote 直连模式（LAN/VPN）。
func (m *Manager) EnableDirect(port int) error {
	if m.ExePath == "" {
		return fmt.Errorf("未找到 TailRemote 程序")
	}
	if port == 0 {
		port = m.DirectPort
	}
	ctx, cancel := context.WithTimeout(context.Background(), 10*time.Second)
	defer cancel()
	out, err := exec.CommandContext(ctx, m.ExePath, "direct", "on", "--port", fmt.Sprintf("%d", port)).CombinedOutput()
	if err != nil {
		return fmt.Errorf("开启 TailRemote 直连模式失败：%v: %s", err, strings.TrimSpace(string(out)))
	}
	deadline := time.Now().Add(8 * time.Second)
	for time.Now().Before(deadline) {
		if st, e := m.Status(); e == nil && st.Direct.Enabled {
			return nil
		}
		time.Sleep(400 * time.Millisecond)
	}
	return fmt.Errorf("TailRemote 直连模式未生效")
}

// RotateToken 重置 TailRemote 直连 Token。
func (m *Manager) RotateToken() error {
	if m.ExePath == "" {
		return fmt.Errorf("未找到 TailRemote 程序")
	}
	ctx, cancel := context.WithTimeout(context.Background(), 10*time.Second)
	defer cancel()
	out, err := exec.CommandContext(ctx, m.ExePath, "direct", "rotate-token").CombinedOutput()
	if err != nil {
		return fmt.Errorf("重置直连 Token 失败：%v: %s", err, strings.TrimSpace(string(out)))
	}
	return nil
}

// Stop 停止 TailRemote 主机。
func (m *Manager) Stop() error {
	if m.ExePath == "" {
		return fmt.Errorf("未找到 TailRemote 程序")
	}
	if runtime.GOOS == "linux" && m.unitInstalled() {
		if out, err := m.systemctlUser("stop", UserUnitName); err != nil {
			return fmt.Errorf("停止 TailRemote 用户服务失败：%v: %s", err, strings.TrimSpace(string(out)))
		}
		return nil
	}

	ctx, cancel := context.WithTimeout(context.Background(), 15*time.Second)
	defer cancel()
	out, err := exec.CommandContext(ctx, m.ExePath, "stop").CombinedOutput()
	if err != nil {
		if runtime.GOOS == "windows" {
			// 便携模式（--tray）下 stop 可能无效，兜底结束进程
			_ = exec.Command("taskkill", "/IM", "TailRemote.exe", "/F").Run()
			return nil
		}
		m.mu.Lock()
		pid := m.pid
		m.mu.Unlock()
		if pid > 0 {
			if p, e := os.FindProcess(pid); e == nil {
				_ = p.Kill()
				m.mu.Lock()
				m.pid = 0
				m.mu.Unlock()
				return nil
			}
		}
		return fmt.Errorf("停止 TailRemote 失败：%v: %s", err, strings.TrimSpace(string(out)))
	}
	return nil
}

// URLFor 用指定 IP 和状态中的 Token 拼出访问地址。
func (m *Manager) URLFor(st *Status, ip string) string {
	if st == nil || !st.Direct.Enabled || ip == "" {
		return ""
	}
	port := st.Direct.Port
	if port == 0 {
		port = m.DirectPort
	}
	if st.Direct.Token != "" {
		if isShortToken(st.Direct.Token) {
			return fmt.Sprintf("http://%s:%d/t/%s", ip, port, st.Direct.Token)
		}
		return fmt.Sprintf("http://%s:%d/?token=%s", ip, port, st.Direct.Token)
	}
	for _, raw := range st.Direct.URLs {
		if u, err := url.Parse(raw); err == nil && u.Hostname() == ip {
			return raw
		}
	}
	return ""
}

// DirectURL 查询状态并用指定 IP 拼出访问地址。
func (m *Manager) DirectURL(ip string) string {
	st, err := m.Status()
	if err != nil {
		return ""
	}
	return m.URLFor(st, ip)
}

func isShortToken(token string) bool {
	if len(token) != 8 {
		return false
	}
	for _, r := range token {
		if !strings.ContainsRune("0123456789ABCDEFGHJKMNPQRSTVWXYZ", r) {
			return false
		}
	}
	return true
}
