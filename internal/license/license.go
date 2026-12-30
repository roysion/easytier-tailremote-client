// Package license 实现硬件码授权的签发与离线验签。
//
// 授权码格式：ETL1.<base64url(JSON payload)>.<base64url(Ed25519 signature)>
// 签名对象是 JSON payload 的原始字节，客户端内置公钥离线校验。
package license

import (
	"crypto/ed25519"
	"encoding/base64"
	"encoding/json"
	"errors"
	"fmt"
	"strings"
	"time"
)

// Prefix 是授权码前缀。
const Prefix = "ETL1."

// NetworkConfig 是随授权码下发的 EasyTier 配置。
type NetworkConfig struct {
	NetworkName   string         `json:"network_name"`
	NetworkSecret string         `json:"network_secret,omitempty"`
	Peers         []string       `json:"peers,omitempty"`
	IPv4          string         `json:"ipv4,omitempty"`
	Hostname      string         `json:"hostname,omitempty"`
	Listeners     []string       `json:"listeners,omitempty"`
	RPCPort       int            `json:"rpc_port,omitempty"`
	Flags         map[string]any `json:"flags,omitempty"`
}

// TailRemoteConfig 是随授权码下发的 TailRemote 参数。
type TailRemoteConfig struct {
	DirectPort int `json:"direct_port,omitempty"`
}

// Payload 是授权码内容。
type Payload struct {
	Version    int               `json:"v"`
	HWID       string            `json:"hwid"`
	Name       string            `json:"name,omitempty"`
	IssuedAt   string            `json:"issued_at"`
	ExpiresAt  string            `json:"expires_at,omitempty"`
	Network    *NetworkConfig    `json:"network,omitempty"`
	TailRemote *TailRemoteConfig `json:"tailremote,omitempty"`
}

// PublicKey 返回内置的 Ed25519 公钥。
func PublicKey() ed25519.PublicKey {
	b, err := base64.StdEncoding.DecodeString(publicKeyBase64)
	if err != nil {
		panic("内置授权公钥无效: " + err.Error())
	}
	return ed25519.PublicKey(b)
}

// Sign 使用私钥签发授权码。
func Sign(p Payload, priv ed25519.PrivateKey) (string, error) {
	if len(priv) != ed25519.PrivateKeySize {
		return "", errors.New("私钥长度不正确")
	}
	body, err := json.Marshal(p)
	if err != nil {
		return "", err
	}
	sig := ed25519.Sign(priv, body)
	return Prefix + base64.RawURLEncoding.EncodeToString(body) + "." + base64.RawURLEncoding.EncodeToString(sig), nil
}

// Normalize 去除授权码中的空白字符。
func Normalize(s string) string {
	s = strings.TrimSpace(s)
	return strings.NewReplacer("\n", "", "\r", "", "\t", "", " ", "").Replace(s)
}

// Parse 使用内置公钥校验授权码签名、硬件码与有效期。
func Parse(code string, now time.Time, hwid string) (*Payload, error) {
	return ParseWithKey(code, now, hwid, PublicKey())
}

// ParseWithKey 使用指定公钥校验授权码（测试与轮换时使用）。
func ParseWithKey(code string, now time.Time, hwid string, pub ed25519.PublicKey) (*Payload, error) {
	code = Normalize(code)
	if code == "" {
		return nil, errors.New("授权码为空")
	}
	if !strings.HasPrefix(code, Prefix) {
		return nil, errors.New("授权码格式不正确（应以 ETL1. 开头）")
	}
	parts := strings.Split(strings.TrimPrefix(code, Prefix), ".")
	if len(parts) != 2 {
		return nil, errors.New("授权码格式不正确")
	}
	body, err := base64.RawURLEncoding.DecodeString(parts[0])
	if err != nil {
		return nil, errors.New("授权码内容无法解码")
	}
	sig, err := base64.RawURLEncoding.DecodeString(parts[1])
	if err != nil {
		return nil, errors.New("授权码签名无法解码")
	}
	if !ed25519.Verify(pub, body, sig) {
		return nil, errors.New("授权码签名无效")
	}
	var p Payload
	if err := json.Unmarshal(body, &p); err != nil {
		return nil, errors.New("授权码内容格式错误")
	}
	if p.Version != 1 {
		return nil, fmt.Errorf("不支持的授权版本：%d", p.Version)
	}
	if p.HWID == "" {
		return nil, errors.New("授权码缺少硬件码")
	}
	if hwid != "" && !strings.EqualFold(p.HWID, hwid) {
		return nil, errors.New("授权码与本机硬件码不匹配")
	}
	if p.ExpiresAt != "" {
		t, err := time.Parse(time.RFC3339, p.ExpiresAt)
		if err != nil {
			return nil, errors.New("授权码到期时间格式错误")
		}
		if now.After(t) {
			return nil, fmt.Errorf("授权已于 %s 过期", t.Local().Format("2006-01-02 15:04"))
		}
	}
	if p.IssuedAt != "" {
		if t, err := time.Parse(time.RFC3339, p.IssuedAt); err == nil && now.Before(t.Add(-24*time.Hour)) {
			return nil, errors.New("授权码签发时间异常（请检查系统时间）")
		}
	}
	return &p, nil
}
