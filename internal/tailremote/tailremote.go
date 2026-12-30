// Package tailremote 负责定位、启动 TailRemote 主机并读取其本地状态。
package tailremote

import (
	"encoding/json"
	"fmt"
	"io"
	"net/http"
	"os"
	"os/exec"
	"path/filepath"
	"runtime"
	"strings"
	"time"
)

// Status 是 TailRemote 本地 /api/status 的返回内容（只取用到的字段）。
type Status struct {
	URL          string `json:"url"`
	NetworkError string `json:"networkError"`
	Connections  int    `json:"connections"`
	Direct       struct {
		Enabled bool   `json:"enabled"`
		Port    int    `json:"port"`
		Token   string `json:"token"`
	} `json:"direct"`
}

// Manager 管理 TailRemote 主机。
type Manager struct {
	DataDir    string
	ExePath    string
	HostPort   int
	DirectPort int
}

// New 创建 TailRemote 管理器。
func New(dataDir string) *Manager {
	return &Manager{
		DataDir:    dataDir,
		ExePath:    findExe(),
		HostPort:   7442,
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

// EnsureRunning 确保 TailRemote 主机在运行。
func (m *Manager) EnsureRunning() error {
	if m.ExePath == "" {
		return fmt.Errorf("未找到 TailRemote 程序（%s）", filepath.Base(m.exeName()))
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
	deadline := time.Now().Add(12 * time.Second)
	for time.Now().Before(deadline) {
		if _, e := m.Status(); e == nil {
			return nil
		}
		time.Sleep(400 * time.Millisecond)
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
	cmd := exec.Command(m.ExePath, "start")
	cmd.Env = os.Environ()
	out, err := cmd.CombinedOutput()
	if err != nil {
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
	cmd := exec.Command(m.ExePath, "direct", "on", "--port", fmt.Sprintf("%d", port))
	out, err := cmd.CombinedOutput()
	if err != nil {
		return fmt.Errorf("开启 TailRemote 直连模式失败：%v: %s", err, strings.TrimSpace(string(out)))
	}
	deadline := time.Now().Add(6 * time.Second)
	for time.Now().Before(deadline) {
		if st, e := m.Status(); e == nil && st.Direct.Enabled {
			return nil
		}
		time.Sleep(300 * time.Millisecond)
	}
	return fmt.Errorf("TailRemote 直连模式未生效")
}

// Stop 停止 TailRemote 主机。
func (m *Manager) Stop() error {
	if m.ExePath == "" {
		return fmt.Errorf("未找到 TailRemote 程序")
	}
	out, err := exec.Command(m.ExePath, "stop").CombinedOutput()
	if err != nil {
		return fmt.Errorf("停止 TailRemote 失败：%v: %s", err, strings.TrimSpace(string(out)))
	}
	return nil
}

// DirectURL 用指定 IP 和当前直连 Token 拼出访问地址。
func (m *Manager) DirectURL(ip string) string {
	if ip == "" || m.ExePath == "" {
		return ""
	}
	st, err := m.Status()
	if err != nil || !st.Direct.Enabled || st.Direct.Token == "" {
		return ""
	}
	port := st.Direct.Port
	if port == 0 {
		port = m.DirectPort
	}
	if isShortToken(st.Direct.Token) {
		return fmt.Sprintf("http://%s:%d/t/%s", ip, port, st.Direct.Token)
	}
	return fmt.Sprintf("http://%s:%d/?token=%s", ip, port, st.Direct.Token)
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
