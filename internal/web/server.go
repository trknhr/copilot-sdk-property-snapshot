package web

import (
	"context"
	"embed"
	"encoding/json"
	"html/template"
	"io/fs"
	"net/http"
	"strings"

	"golang.org/x/oauth2"
	ghoauth "golang.org/x/oauth2/github"

	"propertysnapshot/internal/auth"
	"propertysnapshot/internal/config"
	"propertysnapshot/internal/copilotapp"
	"propertysnapshot/internal/geocode"
)

//go:embed templates/*.html static/*
var assets embed.FS

type Server struct {
	cfg       config.Config
	store     *auth.Store
	templates *template.Template
	oauth     *oauth2.Config
	geocoder  *geocode.Client
	reporter  *copilotapp.Service
	mux       *http.ServeMux
}

type indexData struct {
	Authenticated bool
}

type generateRequest struct {
	Address string `json:"address"`
}

type generateResponse struct {
	Report any `json:"report"`
}

func NewServer(cfg config.Config) (*Server, error) {
	tmpl, err := template.ParseFS(assets, "templates/*.html")
	if err != nil {
		return nil, err
	}
	staticFS, err := fs.Sub(assets, "static")
	if err != nil {
		return nil, err
	}

	s := &Server{
		cfg:       cfg,
		store:     auth.NewStore(),
		templates: tmpl,
		oauth: &oauth2.Config{
			ClientID:     cfg.GitHubClientID,
			ClientSecret: cfg.GitHubClientSecret,
			RedirectURL:  cfg.GitHubCallbackURL,
			Scopes:       []string{"copilot"},
			Endpoint:     ghoauth.Endpoint,
		},
		geocoder: geocode.NewClient(cfg.GSIGeocoderURL),
		reporter: copilotapp.New(cfg),
		mux:      http.NewServeMux(),
	}

	staticServer := http.FileServer(http.FS(staticFS))
	s.mux.Handle("GET /static/", http.StripPrefix("/static/", staticServer))
	s.mux.HandleFunc("GET /", s.handleIndex)
	s.mux.HandleFunc("GET /auth/login", s.handleGitHubLogin)
	s.mux.HandleFunc("GET /auth/callback", s.handleGitHubCallback)
	s.mux.HandleFunc("POST /auth/logout", s.handleLogout)
	s.mux.HandleFunc("POST /api/report", s.handleGenerateReport)

	return s, nil
}

func (s *Server) Handler() http.Handler {
	return s.mux
}

func (s *Server) handleIndex(w http.ResponseWriter, r *http.Request) {
	_, ok := s.currentSession(r)
	if err := s.templates.ExecuteTemplate(w, "index.html", indexData{
		Authenticated: ok,
	}); err != nil {
		http.Error(w, err.Error(), http.StatusInternalServerError)
	}
}

func (s *Server) handleGitHubLogin(w http.ResponseWriter, r *http.Request) {
	state, err := s.store.NewOAuthState()
	if err != nil {
		http.Error(w, "failed to initialize oauth state", http.StatusInternalServerError)
		return
	}

	http.Redirect(w, r, s.oauth.AuthCodeURL(state), http.StatusTemporaryRedirect)
}

func (s *Server) handleGitHubCallback(w http.ResponseWriter, r *http.Request) {
	if !s.store.ConsumeOAuthState(r.URL.Query().Get("state")) {
		http.Error(w, "invalid oauth state", http.StatusBadRequest)
		return
	}

	token, err := s.oauth.Exchange(r.Context(), r.URL.Query().Get("code"))
	if err != nil {
		http.Error(w, "github oauth exchange failed", http.StatusBadGateway)
		return
	}
	if strings.TrimSpace(token.AccessToken) == "" {
		http.Error(w, "github oauth returned empty token", http.StatusBadGateway)
		return
	}

	session, err := s.store.NewSession(token.AccessToken)
	if err != nil {
		http.Error(w, "failed to create session", http.StatusInternalServerError)
		return
	}

	http.SetCookie(w, &http.Cookie{
		Name:     s.cfg.SessionCookieName,
		Value:    session.ID,
		Path:     "/",
		HttpOnly: true,
		SameSite: http.SameSiteLaxMode,
		Secure:   s.cfg.SessionSecure,
	})
	http.Redirect(w, r, "/", http.StatusTemporaryRedirect)
}

func (s *Server) handleLogout(w http.ResponseWriter, r *http.Request) {
	if session, ok := s.currentSession(r); ok {
		s.store.DeleteSession(session.ID)
	}

	http.SetCookie(w, &http.Cookie{
		Name:     s.cfg.SessionCookieName,
		Value:    "",
		Path:     "/",
		MaxAge:   -1,
		HttpOnly: true,
		SameSite: http.SameSiteLaxMode,
		Secure:   s.cfg.SessionSecure,
	})
	w.WriteHeader(http.StatusNoContent)
}

func (s *Server) handleGenerateReport(w http.ResponseWriter, r *http.Request) {
	session, ok := s.currentSession(r)
	if !ok {
		writeJSON(w, http.StatusUnauthorized, map[string]string{"error": "GitHub認証が必要です。"})
		return
	}

	var req generateRequest
	if err := json.NewDecoder(r.Body).Decode(&req); err != nil {
		writeJSON(w, http.StatusBadRequest, map[string]string{"error": "リクエストを読み取れませんでした。"})
		return
	}

	address := strings.TrimSpace(req.Address)
	if address == "" {
		writeJSON(w, http.StatusBadRequest, map[string]string{"error": "住所を入力してください。"})
		return
	}

	ctx, cancel := context.WithTimeout(r.Context(), s.cfg.RequestTimeout)
	defer cancel()

	location, err := s.geocoder.Geocode(ctx, address)
	if err != nil {
		writeJSON(w, http.StatusBadGateway, map[string]string{"error": "住所から座標を取得できませんでした: " + err.Error()})
		return
	}

	propertyReport, raw, err := s.reporter.GeneratePropertySnapshot(ctx, session.GitHubToken, location)
	if err != nil {
		response := map[string]string{"error": "レポート生成に失敗しました: " + err.Error()}
		if raw != "" {
			response["raw"] = raw
		}
		writeJSON(w, http.StatusBadGateway, response)
		return
	}

	writeJSON(w, http.StatusOK, generateResponse{Report: propertyReport})
}

func (s *Server) currentSession(r *http.Request) (auth.Session, bool) {
	cookie, err := r.Cookie(s.cfg.SessionCookieName)
	if err != nil {
		return auth.Session{}, false
	}
	return s.store.GetSession(cookie.Value)
}

func writeJSON(w http.ResponseWriter, statusCode int, payload any) {
	w.Header().Set("Content-Type", "application/json; charset=utf-8")
	w.WriteHeader(statusCode)
	_ = json.NewEncoder(w).Encode(payload)
}
