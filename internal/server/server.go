// Package server 提供本地管理界面与 JSON API。
package server

import (
	"crypto/rand"
	"crypto/subtle"
	"encoding/hex"
	"encoding/json"
	"io/fs"
	"net/http"
	"strconv"

	qrcode "github.com/skip2/go-qrcode"

	"github.com/roysion/easytier-tailremote-client/internal/app"
	"github.com/roysion/easytier-tailremote-client/internal/webui"
)

// Server 是本地管理服务器。
type Server struct {
	App   *app.App
	Token string
	mux   *http.ServeMux
}

// New 创建服务器并注册路由。
func New(a *app.App) *Server {
	s := &Server{App: a, Token: randToken(), mux: http.NewServeMux()}
	s.mux.HandleFunc("/api/state", s.handleState)
	s.mux.HandleFunc("/api/activate", s.handleActivate)
	s.mux.HandleFunc("/api/deactivate", s.handleDeactivate)
	s.mux.HandleFunc("/api/easytier/start", s.handleETStart)
	s.mux.HandleFunc("/api/easytier/stop", s.handleETStop)
	s.mux.HandleFunc("/api/tailremote/start", s.handleTRStart)
	s.mux.HandleFunc("/api/tailremote/stop", s.handleTRStop)
	s.mux.HandleFunc("/api/autostart", s.handleAutostart)
	s.mux.HandleFunc("/api/qr", s.handleQR)
	s.mux.HandleFunc("/api/logs", s.handleLogs)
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
func (s *Server) Handler() http.Handler {
	return http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		if r.URL.Path == "/" {
			if tok := r.URL.Query().Get("token"); tok != "" {
				if subtle.ConstantTimeCompare([]byte(tok), []byte(s.Token)) == 1 {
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

func (s *Server) handleActivate(w http.ResponseWriter, r *http.Request) {
	if r.Method != http.MethodPost {
		writeErr(w, http.StatusMethodNotAllowed, "仅支持 POST")
		return
	}
	var req struct {
		Code string `json:"code"`
	}
	if err := json.NewDecoder(r.Body).Decode(&req); err != nil {
		writeErr(w, http.StatusBadRequest, "请求格式错误")
		return
	}
	if err := s.App.Activate(req.Code); err != nil {
		writeErr(w, http.StatusBadRequest, err.Error())
		return
	}
	writeJSON(w, http.StatusOK, s.App.State())
}

func (s *Server) handleDeactivate(w http.ResponseWriter, r *http.Request) {
	if r.Method != http.MethodPost {
		writeErr(w, http.StatusMethodNotAllowed, "仅支持 POST")
		return
	}
	if err := s.App.Deactivate(); err != nil {
		writeErr(w, http.StatusInternalServerError, err.Error())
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

func writeJSON(w http.ResponseWriter, code int, v any) {
	w.Header().Set("Content-Type", "application/json; charset=utf-8")
	w.Header().Set("Cache-Control", "no-store")
	w.WriteHeader(code)
	_ = json.NewEncoder(w).Encode(v)
}

func writeErr(w http.ResponseWriter, code int, msg string) {
	writeJSON(w, code, map[string]string{"error": msg})
}

