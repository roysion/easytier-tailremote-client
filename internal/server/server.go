// Package server 提供本地管理界面与 JSON API。
package server

import (
	"archive/zip"
	"bytes"
	"crypto/rand"
	"crypto/subtle"
	"encoding/hex"
	"encoding/json"
	"fmt"
	"io/fs"
	"net"
	"net/http"
	"os"
	"path/filepath"
	"regexp"
	"runtime"
	"strconv"
	"strings"
	"sync"

	qrcode "github.com/skip2/go-qrcode"

	"github.com/roysion/easytier-tailremote-client/internal/app"
	"github.com/roysion/easytier-tailremote-client/internal/config"
	"github.com/roysion/easytier-tailremote-client/internal/update"
	"github.com/roysion/easytier-tailremote-client/internal/version"
	"github.com/roysion/easytier-tailremote-client/internal/webui"
)

// Server 是本地管理服务器。
type Server struct {
	App      *app.App
	Token    string
	URLToken string
	mux      *http.ServeMux
	mu       sync.Mutex
}

// New 创建服务器并注册路由。
func New(a *app.App) *Server {
	s := &Server{App: a, Token: randToken(), URLToken: randToken(), mux: http.NewServeMux()}
	s.mux.HandleFunc("/api/state", s.handleState)
	s.mux.HandleFunc("/api/network", s.handleNetwork)
	s.mux.HandleFunc("/api/easytier/start", s.handleETStart)
	s.mux.HandleFunc("/api/easytier/stop", s.handleETStop)
	s.mux.HandleFunc("/api/easytier/restart", s.handleETRestart)
	s.mux.HandleFunc("/api/tailremote/start", s.handleTRStart)
	s.mux.HandleFunc("/api/tailremote/stop", s.handleTRStop)
	s.mux.HandleFunc("/api/tailremote/rotate-token", s.handleTRRotate)
	s.mux.HandleFunc("/api/autostart", s.handleAutostart)
	s.mux.HandleFunc("/api/qr", s.handleQR)
	s.mux.HandleFunc("/api/logs", s.handleLogs)
	s.mux.HandleFunc("/api/diagnostics", s.handleDiagnostics)
	s.mux.HandleFunc("/api/update/check", s.handleUpdate)
	sub, _ := fs.Sub(webui.FS, "assets")
	s.mux.Handle("/", http.FileServer(http.FS(sub)))
	return s
}

func randToken() string {
	b := make([]byte, 24)
	if _, err := rand.Read(b); err != nil {
		return "insecure-token"
	}
	return hex.EncodeToString(b)
}

// Handler 返回带鉴权的 HTTP 处理器。
// 首次访问使用一次性 URL token 换取会话 Cookie；之后 URL 中的 token 失效。
func (s *Server) Handler() http.Handler {
	return http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		if r.URL.Path == "/" {
			if tok := r.URL.Query().Get("token"); tok != "" {
				if s.acceptURLToken(tok) {
					http.SetCookie(w, &http.Cookie{
						Name:     "etr_token",
						Value:    s.Token,
						Path:     "/",
						HttpOnly: true,
						SameSite: http.SameSiteStrictMode,
					})
					http.Redirect(w, r, "/", http.StatusFound)
					return
				}
				http.Error(w, "invalid token", http.StatusUnauthorized)
				return
			}
		}
		if !s.authorized(r) {
			http.Error(w, "unauthorized", http.StatusUnauthorized)
			return
		}
		s.mux.ServeHTTP(w, r)
	})
}

func (s *Server) acceptURLToken(tok string) bool {
	s.mu.Lock()
	defer s.mu.Unlock()
	// 首次启动的一次性 token
	if s.URLToken != "" && subtle.ConstantTimeCompare([]byte(tok), []byte(s.URLToken)) == 1 {
		s.URLToken = ""
		return true
	}
	// ui.url 中保存的会话 token（同一用户本机可重复打开）
	return subtle.ConstantTimeCompare([]byte(tok), []byte(s.Token)) == 1
}

func (s *Server) authorized(r *http.Request) bool {
	tok := ""
	if c, err := r.Cookie("etr_token"); err == nil {
		tok = c.Value
	}
	if tok == "" {
		tok = r.Header.Get("X-ETR-Token")
	}
	return tok != "" && subtle.ConstantTimeCompare([]byte(tok), []byte(s.Token)) == 1
}

func (s *Server) handleState(w http.ResponseWriter, _ *http.Request) {
	writeJSON(w, http.StatusOK, s.App.State())
}

func (s *Server) handleNetwork(w http.ResponseWriter, r *http.Request) {
	if r.Method != http.MethodPost {
		writeErr(w, http.StatusMethodNotAllowed, "仅支持 POST")
		return
	}
	var cfg config.NetworkConfig
	if err := json.NewDecoder(r.Body).Decode(&cfg); err != nil {
		writeErr(w, http.StatusBadRequest, "请求格式错误")
		return
	}
	if v := strings.TrimSpace(cfg.IPv4); v != "" {
		if _, _, err := net.ParseCIDR(v); err != nil && net.ParseIP(v) == nil {
			writeErr(w, http.StatusBadRequest, "虚拟 IPv4 格式错误，例如 10.126.126.100/24")
			return
		}
	}
	if err := s.App.SetNetwork(&cfg); err != nil {
		writeErr(w, http.StatusBadRequest, err.Error())
		return
	}
	writeJSON(w, http.StatusOK, s.App.State())
}

func (s *Server) handleETStart(w http.ResponseWriter, r *http.Request) {
	if r.Method != http.MethodPost {
		writeErr(w, http.StatusMethodNotAllowed, "仅支持 POST")
		return
	}
	if err := s.App.StartEasyTier(); err != nil {
		writeErr(w, http.StatusBadRequest, err.Error())
		return
	}
	writeJSON(w, http.StatusOK, s.App.State())
}

func (s *Server) handleETStop(w http.ResponseWriter, r *http.Request) {
	if r.Method != http.MethodPost {
		writeErr(w, http.StatusMethodNotAllowed, "仅支持 POST")
		return
	}
	if err := s.App.StopEasyTier(); err != nil {
		writeErr(w, http.StatusBadRequest, err.Error())
		return
	}
	writeJSON(w, http.StatusOK, s.App.State())
}

func (s *Server) handleETRestart(w http.ResponseWriter, r *http.Request) {
	if r.Method != http.MethodPost {
		writeErr(w, http.StatusMethodNotAllowed, "仅支持 POST")
		return
	}
	if err := s.App.RestartEasyTier(); err != nil {
		writeErr(w, http.StatusBadRequest, err.Error())
		return
	}
	writeJSON(w, http.StatusOK, s.App.State())
}

func (s *Server) handleTRStart(w http.ResponseWriter, r *http.Request) {
	if r.Method != http.MethodPost {
		writeErr(w, http.StatusMethodNotAllowed, "仅支持 POST")
		return
	}
	if err := s.App.StartTailRemote(); err != nil {
		writeErr(w, http.StatusBadRequest, err.Error())
		return
	}
	writeJSON(w, http.StatusOK, s.App.State())
}

func (s *Server) handleTRStop(w http.ResponseWriter, r *http.Request) {
	if r.Method != http.MethodPost {
		writeErr(w, http.StatusMethodNotAllowed, "仅支持 POST")
		return
	}
	if err := s.App.StopTailRemote(); err != nil {
		writeErr(w, http.StatusBadRequest, err.Error())
		return
	}
	writeJSON(w, http.StatusOK, s.App.State())
}

func (s *Server) handleTRRotate(w http.ResponseWriter, r *http.Request) {
	if r.Method != http.MethodPost {
		writeErr(w, http.StatusMethodNotAllowed, "仅支持 POST")
		return
	}
	if err := s.App.RotateTailRemoteToken(); err != nil {
		writeErr(w, http.StatusBadRequest, err.Error())
		return
	}
	writeJSON(w, http.StatusOK, s.App.State())
}

func (s *Server) handleAutostart(w http.ResponseWriter, r *http.Request) {
	if r.Method != http.MethodPost {
		writeErr(w, http.StatusMethodNotAllowed, "仅支持 POST")
		return
	}
	var req struct {
		Client     bool `json:"client"`
		EasyTier   bool `json:"easytier"`
		TailRemote bool `json:"tailremote"`
	}
	if err := json.NewDecoder(r.Body).Decode(&req); err != nil {
		writeErr(w, http.StatusBadRequest, "请求格式错误")
		return
	}
	if err := s.App.SetAutostart(req.Client, req.EasyTier, req.TailRemote); err != nil {
		writeErr(w, http.StatusBadRequest, err.Error())
		return
	}
	writeJSON(w, http.StatusOK, s.App.State())
}

func (s *Server) handleQR(w http.ResponseWriter, r *http.Request) {
	text := r.URL.Query().Get("text")
	if text == "" {
		writeErr(w, http.StatusBadRequest, "缺少 text 参数")
		return
	}
	png, err := qrcode.Encode(text, qrcode.Medium, 280)
	if err != nil {
		writeErr(w, http.StatusInternalServerError, err.Error())
		return
	}
	w.Header().Set("Content-Type", "image/png")
	w.Header().Set("Cache-Control", "no-store")
	_, _ = w.Write(png)
}

func (s *Server) handleLogs(w http.ResponseWriter, r *http.Request) {
	name := r.URL.Query().Get("name")
	switch name {
	case "client", "easytier", "tailremote":
	default:
		writeErr(w, http.StatusBadRequest, "日志名称无效")
		return
	}
	lines, _ := strconv.Atoi(r.URL.Query().Get("lines"))
	writeJSON(w, http.StatusOK, map[string]string{"text": s.App.Logs(name, lines)})
}

func (s *Server) handleDiagnostics(w http.ResponseWriter, _ *http.Request) {
	var buf bytes.Buffer
	zw := zip.NewWriter(&buf)
	add := func(name string, data []byte) {
		if f, err := zw.Create(name); err == nil {
			_, _ = f.Write(data)
		}
	}

	st := s.App.State()
	st.Network.NetworkSecret = ""
	if b, err := json.MarshalIndent(st, "", "  "); err == nil {
		add("state.json", b)
	}
	if b, err := os.ReadFile(filepath.Join(s.App.DataDir, "config.json")); err == nil {
		var cfg config.Local
		if json.Unmarshal(b, &cfg) == nil {
			if cfg.Network != nil {
				cfg.Network.NetworkSecret = ""
			}
			if b2, err := json.MarshalIndent(cfg, "", "  "); err == nil {
				add("config.json", b2)
			}
		}
	}
	if b, err := os.ReadFile(filepath.Join(s.App.DataDir, "easytier.toml")); err == nil {
		re := regexp.MustCompile(`(?m)^network_secret\s*=\s*".*"$`)
		add("easytier.toml", re.ReplaceAll(b, []byte(`network_secret = "<redacted>"`)))
	}
	for _, name := range []string{"client", "easytier"} {
		if b, err := os.ReadFile(filepath.Join(s.App.DataDir, "logs", name+".log")); err == nil {
			add("logs/"+name+".log", tailBytes(b, 256*1024))
		}
	}
	add("version.txt", []byte(fmt.Sprintf("%s (%s/%s)\n", version.Version, runtime.GOOS, runtime.GOARCH)))
	_ = zw.Close()

	w.Header().Set("Content-Type", "application/zip")
	w.Header().Set("Content-Disposition", `attachment; filename="easytier-remote-diagnostics.zip"`)
	w.Header().Set("Cache-Control", "no-store")
	_, _ = w.Write(buf.Bytes())
}

func (s *Server) handleUpdate(w http.ResponseWriter, _ *http.Request) {
	rel, available, err := update.Check(version.Version)
	if err != nil {
		writeJSON(w, http.StatusOK, map[string]any{
			"current":   version.Version,
			"available": false,
			"error":     err.Error(),
		})
		return
	}
	writeJSON(w, http.StatusOK, map[string]any{
		"current":   version.Version,
		"latest":    rel.TagName,
		"url":       rel.HTMLURL,
		"available": available,
	})
}

func tailBytes(b []byte, max int) []byte {
	if len(b) <= max {
		return b
	}
	return b[len(b)-max:]
}

func writeJSON(w http.ResponseWriter, code int, v any) {
	w.Header().Set("Content-Type", "application/json; charset=utf-8")
	w.Header().Set("Cache-Control", "no-store")
	w.WriteHeader(code)
	_ = json.NewEncoder(w).Encode(v)
}

func writeErr(w http.ResponseWriter, code int, msg string) {
	writeJSON(w, code, map[string]string{"error": msg})
}
