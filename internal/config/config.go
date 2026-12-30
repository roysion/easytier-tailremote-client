// Package config 管理客户端本地配置。
package config

import (
	"encoding/json"
	"os"
	"path/filepath"
)

// Local 是本地配置文件内容。
type Local struct {
	// License 是最后一次成功激活的授权码。
	License string `json:"license,omitempty"`
	// AutoStartClient 控制客户端自身登录后自启。
	AutoStartClient bool `json:"autostart_client"`
	// AutoStartEasyTier 控制 EasyTier 开机服务。
	AutoStartEasyTier bool `json:"autostart_easytier"`
	// AutoStartTailRemote 控制 TailRemote 登录后自启。
	AutoStartTailRemote bool `json:"autostart_tailremote"`
	// TailRemoteDirectPort 是 TailRemote 直连端口，默认 7444。
	TailRemoteDirectPort int `json:"tailremote_direct_port,omitempty"`
}

// Store 是本地配置存储。
type Store struct {
	Path string
	Data Local
}

// DefaultDataDir 返回默认数据目录：
// Windows: %APPDATA%\EasyTierRemote；Linux: $XDG_CONFIG_HOME/EasyTierRemote 或 ~/.config/EasyTierRemote。
func DefaultDataDir() string {
	base, err := os.UserConfigDir()
	if err != nil || base == "" {
		base = "."
	}
	return filepath.Join(base, "EasyTierRemote")
}

// Load 读取配置，不存在时返回空配置。
func Load(dir string) (*Store, error) {
	if err := os.MkdirAll(dir, 0o755); err != nil {
		return nil, err
	}
	s := &Store{Path: filepath.Join(dir, "config.json")}
	b, err := os.ReadFile(s.Path)
	if err == nil {
		_ = json.Unmarshal(b, &s.Data)
	} else if !os.IsNotExist(err) {
		return nil, err
	}
	return s, nil
}

// Save 原子写入配置。
func (s *Store) Save() error {
	b, err := json.MarshalIndent(s.Data, "", "  ")
	if err != nil {
		return err
	}
	tmp := s.Path + ".tmp"
	if err := os.WriteFile(tmp, b, 0o600); err != nil {
		return err
	}
	return os.Rename(tmp, s.Path)
}
