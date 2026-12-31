package easytier

import (
	"context"
	"encoding/json"
	"errors"
	"fmt"
	"os"
	"os/exec"
	"path/filepath"
	"runtime"
	"strings"
	"sync"
	"time"

	"github.com/roysion/easytier-tailremote-client/internal/config"
)

// Peer 是在线节点信息。
type Peer struct {
	Hostname string `json:"hostname"`
	IP       string `json:"ip"`
	Cost     string `json:"cost,omitempty"`
	Tunnel   string `json:"tunnel,omitempty"`
}

// Status 是 EasyTier 运行状态。
type Status struct {
	Running   bool   `json:"running"`
	Hostname  string `json:"hostname,omitempty"`
	VirtualIP string `json:"virtual_ip,omitempty"`
	Version   string `json:"version,omitempty"`
	Peers     []Peer `json:"peers,omitempty"`
	Error     string `json:"error,omitempty"`
}

// Manager 管理 easytier-core 配置与进程。
type Manager struct {
	DataDir    string
	CorePath   string
	CLIPath    string
	ConfigPath string
	RPCPort    int

	mu      sync.Mutex
	child   *exec.Cmd
	running bool
}

// New 创建 EasyTier 管理器并查找随包附带的二进制。
func New(dataDir string) *Manager {
	return &Manager{
		DataDir:    dataDir,
		CorePath:   findBinary("easytier-core"),
		CLIPath:    findBinary("easytier-cli"),
		ConfigPath: filepath.Join(dataDir, "easytier.toml"),
		RPCPort:    15888,
	}
}

func findBinary(name string) string {
	exe := name
	if runtime.GOOS == "windows" {
		exe += ".exe"
	}
	if self, err := os.Executable(); err == nil {
		cand := filepath.Join(filepath.Dir(self), exe)
		if _, err := os.Stat(cand); err == nil {
			return cand
		}
	}
	if cand, err := exec.LookPath(exe); err == nil {
		return cand
	}
	return ""
}

// WriteConfig 写入 EasyTier TOML 配置。
func (m *Manager) WriteConfig(net *config.NetworkConfig, defaultHostname string) error {
	cfg := RenderConfig(net, defaultHostname)
	return os.WriteFile(m.ConfigPath, []byte(cfg), 0o600)
}

// Spawn 直接启动 easytier-core 子进程（需要管理员/root 权限）。
func (m *Manager) Spawn() error {
	if m.CorePath == "" {
		return errors.New("未找到 easytier-core")
	}
	m.mu.Lock()
	defer m.mu.Unlock()
	if m.running {
		return nil
	}
	logDir := filepath.Join(m.DataDir, "logs")
	if err := os.MkdirAll(logDir, 0o755); err != nil {
		return err
	}
	logFile, err := os.OpenFile(filepath.Join(logDir, "easytier.log"), os.O_CREATE|os.O_APPEND|os.O_WRONLY, 0o644)
	if err != nil {
		return err
	}
	cmd := exec.Command(m.CorePath, "-c", m.ConfigPath)
	cmd.Stdout = logFile
	cmd.Stderr = logFile
	cmd.SysProcAttr = detachedAttr()
	if err := cmd.Start(); err != nil {
		logFile.Close()
		return fmt.Errorf("启动 easytier-core 失败：%w", err)
	}
	m.child = cmd
	m.running = true
	go func() {
		_ = cmd.Wait()
		logFile.Close()
		m.mu.Lock()
		m.running = false
		m.mu.Unlock()
	}()
	return nil
}

// Kill 结束由本客户端启动的 easytier-core 子进程。
func (m *Manager) Kill() {
	m.mu.Lock()
	defer m.mu.Unlock()
	if m.child != nil && m.child.Process != nil {
		_ = m.child.Process.Kill()
	}
	m.running = false
}

// Status 通过 easytier-cli 查询运行状态（带超时，避免界面被卡住）。
func (m *Manager) Status() Status {
	if m.CLIPath == "" {
		return Status{Error: "未找到 easytier-cli"}
	}
	base := []string{"-p", fmt.Sprintf("127.0.0.1:%d", m.RPCPort), "-o", "json"}

	ctx, cancel := context.WithTimeout(context.Background(), 3*time.Second)
	defer cancel()
	out, err := exec.CommandContext(ctx, m.CLIPath, append(append([]string{}, base...), "node")...).Output()
	if err != nil {
		return Status{Error: "EasyTier 未运行"}
	}
	obj := parseObject(out)
	if obj == nil {
		return Status{Error: "无法解析 EasyTier 状态"}
	}
	st := Status{
		Running:   true,
		Hostname:  getString(obj, "hostname"),
		VirtualIP: getString(obj, "ipv4_addr"),
		Version:   getString(obj, "version"),
	}

	ctx2, cancel2 := context.WithTimeout(context.Background(), 3*time.Second)
	defer cancel2()
	if pout, err := exec.CommandContext(ctx2, m.CLIPath, append(append([]string{}, base...), "peer")...).Output(); err == nil {
		st.Peers = parsePeers(pout)
	}
	return st
}

func parseObject(data []byte) map[string]any {
	var raw any
	if err := json.Unmarshal(data, &raw); err != nil {
		return nil
	}
	switch v := raw.(type) {
	case map[string]any:
		if inner, ok := v["node_info"].(map[string]any); ok {
			return inner
		}
		return v
	case []any:
		if len(v) > 0 {
			if m, ok := v[0].(map[string]any); ok {
				return m
			}
		}
	}
	return nil
}

func parsePeers(data []byte) []Peer {
	var raw any
	if err := json.Unmarshal(data, &raw); err != nil {
		return nil
	}
	var list []any
	switch v := raw.(type) {
	case []any:
		list = v
	case map[string]any:
		if arr, ok := v["peers"].([]any); ok {
			list = arr
		}
	}
	peers := make([]Peer, 0, len(list))
	for _, item := range list {
		m, ok := item.(map[string]any)
		if !ok {
			continue
		}
		p := Peer{
			Hostname: getString(m, "hostname"),
			IP:       getString(m, "ipv4", "ipv4_addr", "ip"),
			Cost:     getString(m, "cost", "path_latency"),
			Tunnel:   getString(m, "tunnel_proto", "tunnel", "proto"),
		}
		if p.Hostname == "" && p.IP == "" {
			continue
		}
		peers = append(peers, p)
	}
	return peers
}

func getString(m map[string]any, keys ...string) string {
	for _, k := range keys {
		if v, ok := m[k]; ok {
			switch x := v.(type) {
			case string:
				if x != "" {
					return x
				}
			case float64:
				return fmt.Sprintf("%g", x)
			case json.Number:
				return x.String()
			}
		}
	}
	return ""
}

// Display 返回用于显示的节点名。
func (p Peer) Display() string {
	if p.Hostname != "" {
		return p.Hostname
	}
	return p.IP
}

// StripCIDR 去掉地址中的掩码。
func StripCIDR(s string) string {
	if i := strings.Index(s, "/"); i >= 0 {
		return s[:i]
	}
	return s
}
