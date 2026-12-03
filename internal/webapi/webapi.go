package webapi

import (
	"encoding/json"
	"fmt"
	"net/http"
	"os"
	"path/filepath"
	"runtime"
	"strconv"
	"strings"
	"time"

	"CodingMerchant/internal/config"
	"CodingMerchant/internal/database"
	"CodingMerchant/internal/loader"
	"CodingMerchant/internal/runner"
	"CodingMerchant/internal/security"
	"CodingMerchant/internal/setup"
)

type Server struct {
	rootDir     string
	startTime   time.Time
	cfgMgr      *config.Manager
	db          *database.DB
	loader      *loader.Loader
	runner      *runner.Runner
	rateLimiter *security.RateLimiter
}

func NewServer(rootDir string, cfgMgr *config.Manager, db *database.DB, ldr *loader.Loader, run *runner.Runner) *Server {
	return &Server{
		rootDir:     rootDir,
		startTime:   time.Now(),
		cfgMgr:      cfgMgr,
		db:          db,
		loader:      ldr,
		runner:      run,
		rateLimiter: security.NewRateLimiter(45, time.Minute),
	}
}

func (s *Server) Handler() http.Handler {
	mux := http.NewServeMux()

	// API Routes
	mux.HandleFunc("GET /api/health", s.handleHealth)
	mux.HandleFunc("GET /api/system/info", s.handleSystemInfo)
	mux.HandleFunc("GET /api/config", s.handleGetConfig)
	mux.HandleFunc("PUT /api/config", s.handleUpdateConfig)

	mux.HandleFunc("GET /api/setup/status", s.handleSetupStatus)
	mux.HandleFunc("POST /api/setup/check-update", s.handleSetupCheckUpdate)
	mux.HandleFunc("POST /api/setup/complete", s.handleSetupComplete)
	mux.HandleFunc("POST /api/setup/reset", s.handleSetupReset)

	mux.HandleFunc("GET /api/security/status", s.handleSecurityStatus)
	mux.HandleFunc("POST /api/security/unlock", s.handleSecurityUnlock)
	mux.HandleFunc("POST /api/security/lock", s.handleSecurityLock)
	mux.HandleFunc("POST /api/security/password", s.handleSecurityPassword)

	mux.HandleFunc("GET /api/themes", s.handleListThemes)
	mux.HandleFunc("POST /api/themes/activate", s.handleActivateTheme)

	mux.HandleFunc("GET /api/languages", s.handleListLanguages)
	mux.HandleFunc("GET /api/languages/{code}", s.handleGetLanguage)
	mux.HandleFunc("POST /api/languages/activate", s.handleActivateLanguage)

	mux.HandleFunc("GET /api/packages", s.handleListPackages)
	mux.HandleFunc("GET /api/packages/{pkg}/lessons/{unit}/{lesson}", s.handleGetLesson)

	mux.HandleFunc("POST /api/runner/execute", s.handleExecute)

	mux.HandleFunc("GET /api/history", s.handleListHistory)
	mux.HandleFunc("DELETE /api/history", s.handleClearHistory)
	mux.HandleFunc("GET /api/progress", s.handleListProgress)

	mux.HandleFunc("GET /api/drafts/{pkg}/{unit}/{lesson}", s.handleGetDraft)
	mux.HandleFunc("PUT /api/drafts/{pkg}/{unit}/{lesson}", s.handleSaveDraft)
	mux.HandleFunc("DELETE /api/drafts/{pkg}/{unit}/{lesson}", s.handleDeleteDraft)

	mux.HandleFunc("GET /api/extensions", s.handleListExtensions)
	mux.HandleFunc("POST /api/extensions/{id}/toggle", s.handleToggleExtension)
	mux.HandleFunc("GET /api/extensions/{id}/kv", s.handleGetExtensionKV)
	mux.HandleFunc("PUT /api/extensions/{id}/kv", s.handleSetExtensionKV)

	mux.HandleFunc("GET /api/documents", s.handleListDocuments)
	mux.HandleFunc("GET /api/documents/{id}", s.handleGetDocument)

	// Static Assets (Zero-build HCJ + web-vendor + resources)
	mux.Handle("GET /vendor/", http.StripPrefix("/vendor/", s.safeFileServer(filepath.Join(s.rootDir, "libraries", "web-vendor"))))
	mux.Handle("GET /resources/", http.StripPrefix("/resources/", s.safeFileServer(filepath.Join(s.rootDir, "resources"))))
	mux.Handle("GET /css/", http.StripPrefix("/css/", s.safeFileServer(filepath.Join(s.rootDir, "web", "css"))))
	mux.Handle("GET /js/", http.StripPrefix("/js/", s.safeFileServer(filepath.Join(s.rootDir, "web", "js"))))
	mux.Handle("GET /assets/", http.StripPrefix("/assets/", s.safeFileServer(filepath.Join(s.rootDir, "web", "assets"))))
	mux.HandleFunc("GET /favicon.ico", func(w http.ResponseWriter, r *http.Request) {
		http.ServeFile(w, r, filepath.Join(s.rootDir, "web", "assets", "logo.jpg"))
	})

	// Clean HTML page routes (with global initialization gate)
	serveHTML := func(file string) http.HandlerFunc {
		return func(w http.ResponseWriter, r *http.Request) {
			if !s.cfgMgr.GetMain().Initialized {
				http.Redirect(w, r, "/setup", http.StatusFound)
				return
			}
			w.Header().Set("Cache-Control", "no-cache")
			http.ServeFile(w, r, filepath.Join(s.rootDir, "web", file))
		}
	}
	serveSetup := func(w http.ResponseWriter, r *http.Request) {
		if s.cfgMgr.GetMain().Initialized {
			http.Redirect(w, r, "/", http.StatusFound)
			return
		}
		w.Header().Set("Cache-Control", "no-cache")
		http.ServeFile(w, r, filepath.Join(s.rootDir, "web", "setup.html"))
	}
	mux.HandleFunc("GET /setup", serveSetup)
	mux.HandleFunc("GET /setup.html", serveSetup)
	mux.HandleFunc("GET /workspace", serveHTML("workspace.html"))
	mux.HandleFunc("GET /workspace.html", serveHTML("workspace.html"))
	mux.HandleFunc("GET /docs", serveHTML("docs.html"))
	mux.HandleFunc("GET /docs.html", serveHTML("docs.html"))
	mux.HandleFunc("GET /settings", serveHTML("settings.html"))
	mux.HandleFunc("GET /settings.html", serveHTML("settings.html"))
	mux.HandleFunc("GET /about", serveHTML("about.html"))
	mux.HandleFunc("GET /about.html", serveHTML("about.html"))
	mux.HandleFunc("GET /", func(w http.ResponseWriter, r *http.Request) {
		if r.URL.Path != "/" && r.URL.Path != "/index.html" {
			http.NotFound(w, r)
			return
		}
		if !s.cfgMgr.GetMain().Initialized {
			http.Redirect(w, r, "/setup", http.StatusFound)
			return
		}
		w.Header().Set("Cache-Control", "no-cache")
		http.ServeFile(w, r, filepath.Join(s.rootDir, "web", "index.html"))
	})

	return withJSONRecovery(mux)
}

func (s *Server) safeFileServer(dir string) http.Handler {
	fs := http.FileServer(http.Dir(dir))
	return http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		if strings.Contains(r.URL.Path, "..") {
			http.Error(w, "Forbidden", http.StatusForbidden)
			return
		}
		w.Header().Set("Cache-Control", "no-cache")
		fs.ServeHTTP(w, r)
	})
}

func (s *Server) authState(r *http.Request) (hasPassword bool, unlocked bool, expiresAt time.Time) {
	cfg := s.cfgMgr.GetMain()
	hasPassword = cfg.Security.PasswordHash != ""
	if !hasPassword {
		return false, true, time.Time{}
	}
	ok, exp := security.VerifyAuthCookie(r, cfg.Security.SessionKey, time.Now())
	return true, ok, exp
}

func (s *Server) requireSecurityAuth(w http.ResponseWriter, r *http.Request) bool {
	hasPwd, unlocked, _ := s.authState(r)
	if hasPwd && !unlocked {
		writeJSON(w, http.StatusUnauthorized, map[string]any{
			"error": "security password required",
			"code":  "AUTH_REQUIRED",
		})
		return false
	}
	return true
}

func (s *Server) limitBody(w http.ResponseWriter, r *http.Request) {
	cfg := s.cfgMgr.GetMain()
	if cfg.Security.Enabled && cfg.Security.PlanB && r.Body != nil {
		r.Body = http.MaxBytesReader(w, r.Body, security.MaxBodyBytes)
	}
}

func (s *Server) planBEnabled() bool {
	cfg := s.cfgMgr.GetMain()
	return cfg.Security.Enabled && cfg.Security.PlanB
}

func formatExpiry(exp time.Time) string {
	if exp.IsZero() {
		return ""
	}
	return exp.UTC().Format(time.RFC3339)
}

func (s *Server) handleHealth(w http.ResponseWriter, _ *http.Request) {
	mainCfg := s.cfgMgr.GetMain()
	writeJSON(w, http.StatusOK, map[string]any{
		"status":         "ok",
		"initialized":    mainCfg.Initialized,
		"app":            mainCfg.App,
		"app_tag":        config.AppTag,
		"uptime_seconds": int64(time.Since(s.startTime).Seconds()),
	})
}

func (s *Server) handleSystemInfo(w http.ResponseWriter, r *http.Request) {
	mainCfg := s.cfgMgr.GetMain()
	sanitized := mainCfg.Sanitized()
	stats, _ := s.db.Stats()
	hasPwd, unlocked, exp := s.authState(r)
	writeJSON(w, http.StatusOK, map[string]any{
		"app":                 sanitized.App,
		"app_tag":             config.AppTag,
		"initialized":         sanitized.Initialized,
		"port":                sanitized.Server.Port,
		"os":                  runtime.GOOS,
		"arch":                runtime.GOARCH,
		"platform":            config.PlatformArchKey(),
		"go_version":          runtime.Version(),
		"uptime_seconds":      int64(time.Since(s.startTime).Seconds()),
		"toolchains":          s.runner.DetectToolchains(),
		"database":            stats,
		"defaults":            sanitized.Defaults,
		"network":             sanitized.Network,
		"security":            sanitized.Security,
		"has_password":        hasPwd,
		"security_unlocked":   unlocked,
		"security_expires_at": formatExpiry(exp),
	})
}

func (s *Server) handleGetConfig(w http.ResponseWriter, r *http.Request) {
	mainCfg := s.cfgMgr.GetMain()
	hasPwd, unlocked, exp := s.authState(r)
	writeJSON(w, http.StatusOK, map[string]any{
		"main":                mainCfg.Sanitized(),
		"languages":           s.cfgMgr.GetLanguages(),
		"themes":              s.cfgMgr.GetThemes(),
		"has_password":        hasPwd,
		"security_unlocked":   unlocked,
		"security_expires_at": formatExpiry(exp),
	})
}

func (s *Server) handleUpdateConfig(w http.ResponseWriter, r *http.Request) {
	s.limitBody(w, r)
	var body struct {
		Theme             string  `json:"theme"`
		Language          string  `json:"language"`
		Package           string  `json:"package"`
		UserName          *string `json:"user_name"`
		DeveloperMode     *bool   `json:"developer_mode"`
		DeveloperFeatures *struct {
			UnderlyingCode    *bool `json:"underlying_code"`
			GeneralSandbox    *bool `json:"general_sandbox"`
			SQLiteMaintenance *bool `json:"sqlite_maintenance"`
			CustomSecurity    *bool `json:"custom_security"`
		} `json:"developer_features"`
		Security *struct {
			Enabled *bool `json:"enabled"`
			PlanA   *bool `json:"plan_a"`
			PlanB   *bool `json:"plan_b"`
		} `json:"security"`
		Network *struct {
			Mode               *string `json:"mode"`
			ProxyType          *string `json:"proxy_type"`
			ProxyURL           *string `json:"proxy_url"`
			GitHubReverseProxy *string `json:"github_reverse_proxy"`
		} `json:"network"`
		TimeoutMS        int `json:"timeout_ms"`
		CompileTimeoutMS int `json:"compile_timeout_ms"`
		MaxSteps         int `json:"max_steps"`
	}
	if err := json.NewDecoder(r.Body).Decode(&body); err != nil {
		writeErr(w, http.StatusBadRequest, "invalid JSON payload")
		return
	}

	mainCfg := s.cfgMgr.GetMain()
	hasPwd, _, _ := s.authState(r)

	// Determine whether privileged auth is required
	needsAuth := false
	if body.DeveloperMode != nil && *body.DeveloperMode && !mainCfg.Defaults.DeveloperMode {
		needsAuth = true
	}
	if body.DeveloperFeatures != nil && body.DeveloperFeatures.CustomSecurity != nil {
		needsAuth = true
	}
	if body.Security != nil {
		if body.Security.Enabled != nil && !*body.Security.Enabled && mainCfg.Security.Enabled {
			needsAuth = true
		}
		if body.Security.PlanA != nil || body.Security.PlanB != nil {
			needsAuth = true
		}
	}
	if hasPwd && needsAuth && !s.requireSecurityAuth(w, r) {
		return
	}

	if body.Theme != "" {
		mainCfg.Defaults.Theme = body.Theme
		tCfg := s.cfgMgr.GetThemes()
		tCfg.Active = body.Theme
		_ = s.cfgMgr.SaveThemes(tCfg)
	}
	if body.Language != "" {
		mainCfg.Defaults.Language = body.Language
		lCfg := s.cfgMgr.GetLanguages()
		lCfg.Default = body.Language
		_ = s.cfgMgr.SaveLanguages(lCfg)
	}
	if body.Package != "" {
		mainCfg.Defaults.Package = body.Package
	}
	if body.UserName != nil {
		mainCfg.Defaults.UserName = strings.TrimSpace(*body.UserName)
	}
	if body.DeveloperMode != nil {
		mainCfg.Defaults.DeveloperMode = *body.DeveloperMode
	}
	if body.DeveloperFeatures != nil {
		if body.DeveloperFeatures.UnderlyingCode != nil {
			mainCfg.Defaults.DeveloperFeatures.UnderlyingCode = *body.DeveloperFeatures.UnderlyingCode
		}
		if body.DeveloperFeatures.GeneralSandbox != nil {
			mainCfg.Defaults.DeveloperFeatures.GeneralSandbox = *body.DeveloperFeatures.GeneralSandbox
		}
		if body.DeveloperFeatures.SQLiteMaintenance != nil {
			mainCfg.Defaults.DeveloperFeatures.SQLiteMaintenance = *body.DeveloperFeatures.SQLiteMaintenance
		}
		if body.DeveloperFeatures.CustomSecurity != nil {
			mainCfg.Defaults.DeveloperFeatures.CustomSecurity = *body.DeveloperFeatures.CustomSecurity
		}
	}

	if body.Network != nil {
		if body.Network.Mode != nil {
			m := strings.ToLower(strings.TrimSpace(*body.Network.Mode))
			if m == "online" || m == "offline" {
				mainCfg.Network.Mode = m
			}
		}
		if body.Network.ProxyType != nil {
			mainCfg.Network.ProxyType = strings.ToLower(strings.TrimSpace(*body.Network.ProxyType))
		}
		if body.Network.ProxyURL != nil {
			mainCfg.Network.ProxyURL = strings.TrimSpace(*body.Network.ProxyURL)
		}
		if body.Network.GitHubReverseProxy != nil {
			mainCfg.Network.GitHubReverseProxy = strings.TrimSpace(*body.Network.GitHubReverseProxy)
		}
	}

	wasSecEnabled := mainCfg.Security.Enabled
	if body.Security != nil && body.Security.Enabled != nil {
		mainCfg.Security.Enabled = *body.Security.Enabled
	}

	canCustomSec := mainCfg.Defaults.DeveloperMode && mainCfg.Defaults.DeveloperFeatures.CustomSecurity
	if !mainCfg.Security.Enabled {
		if body.Security != nil && ((body.Security.PlanA != nil && *body.Security.PlanA) || (body.Security.PlanB != nil && *body.Security.PlanB)) {
			writeErr(w, http.StatusForbidden, "enable Merchant Security Model first")
			return
		}
		mainCfg.Security.PlanA = false
		mainCfg.Security.PlanB = false
	} else {
		if !wasSecEnabled {
			// Turning Merchant Security Model back ON resets Plan A & Plan B to active unless custom override specified.
			mainCfg.Security.PlanA = true
			mainCfg.Security.PlanB = true
		}
		if body.Security != nil && (body.Security.PlanA != nil || body.Security.PlanB != nil) {
			if !canCustomSec {
				writeErr(w, http.StatusForbidden, "custom security schemes require Developer Mode and Custom Security enabled")
				return
			}
			if body.Security.PlanA != nil {
				mainCfg.Security.PlanA = *body.Security.PlanA
			}
			if body.Security.PlanB != nil {
				mainCfg.Security.PlanB = *body.Security.PlanB
			}
		}
		if !canCustomSec {
			mainCfg.Security.PlanA = true
			mainCfg.Security.PlanB = true
		}
	}

	if body.TimeoutMS >= 500 && body.TimeoutMS <= 60000 {
		mainCfg.Runtime.TimeoutMS = body.TimeoutMS
	}
	if body.CompileTimeoutMS >= 1000 && body.CompileTimeoutMS <= 120000 {
		mainCfg.Runtime.CompileTimeoutMS = body.CompileTimeoutMS
	}
	if body.MaxSteps >= 50 && body.MaxSteps <= 20000 {
		mainCfg.Runtime.MaxSteps = body.MaxSteps
	}
	if err := s.cfgMgr.SaveMain(mainCfg); err != nil {
		writeErr(w, http.StatusInternalServerError, err.Error())
		return
	}
	hasPwdAfter, unlocked, exp := s.authState(r)
	writeJSON(w, http.StatusOK, map[string]any{
		"status":              "ok",
		"main":                mainCfg.Sanitized(),
		"has_password":        hasPwdAfter,
		"security_unlocked":   unlocked,
		"security_expires_at": formatExpiry(exp),
	})
}

// --- Setup Wizard Endpoints ---

func (s *Server) handleSetupStatus(w http.ResponseWriter, r *http.Request) {
	mainCfg := s.cfgMgr.GetMain()
	sanitized := mainCfg.Sanitized()
	themes, _ := s.loader.LoadThemes()
	langs, _ := s.loader.LoadLanguages()
	var langItems []map[string]any
	for _, p := range langs {
		langItems = append(langItems, map[string]any{
			"code":    p.Code,
			"name":    p.Name,
			"author":  p.Author,
			"version": p.Version,
		})
	}
	if langItems == nil {
		langItems = []map[string]any{}
	}
	hasPwd, unlocked, exp := s.authState(r)
	writeJSON(w, http.StatusOK, map[string]any{
		"initialized":         sanitized.Initialized,
		"app":                 sanitized.App,
		"app_tag":             config.AppTag,
		"defaults":            sanitized.Defaults,
		"network":             sanitized.Network,
		"security":            sanitized.Security,
		"has_password":        hasPwd,
		"security_unlocked":   unlocked,
		"security_expires_at": formatExpiry(exp),
		"themes":              themes,
		"languages":           langItems,
	})
}

func (s *Server) handleSetupCheckUpdate(w http.ResponseWriter, r *http.Request) {
	s.limitBody(w, r)
	var body struct {
		ProxyType          *string `json:"proxy_type"`
		ProxyURL           *string `json:"proxy_url"`
		GitHubReverseProxy *string `json:"github_reverse_proxy"`
		Save               bool    `json:"save"`
	}
	if r.Body != nil {
		_ = json.NewDecoder(r.Body).Decode(&body)
	}

	mainCfg := s.cfgMgr.GetMain()
	netCfg := mainCfg.Network
	if body.ProxyType != nil {
		netCfg.ProxyType = strings.ToLower(strings.TrimSpace(*body.ProxyType))
	}
	if body.ProxyURL != nil {
		netCfg.ProxyURL = strings.TrimSpace(*body.ProxyURL)
	}
	if body.GitHubReverseProxy != nil {
		netCfg.GitHubReverseProxy = strings.TrimSpace(*body.GitHubReverseProxy)
	}
	if body.Save {
		mainCfg.Network = netCfg
		if err := s.cfgMgr.SaveMain(mainCfg); err != nil {
			writeErr(w, http.StatusInternalServerError, err.Error())
			return
		}
	}
	// Always perform the release check in online check mode during the setup step
	checkCfg := netCfg
	checkCfg.Mode = "online"
	rel := setup.CheckLatestRelease(r.Context(), config.AppTag, mainCfg.App.Build, checkCfg)
	writeJSON(w, http.StatusOK, map[string]any{
		"release": rel,
		"network": netCfg,
	})
}

func (s *Server) handleSetupComplete(w http.ResponseWriter, r *http.Request) {
	s.limitBody(w, r)
	mainCfg := s.cfgMgr.GetMain()
	if mainCfg.Initialized && mainCfg.Security.PasswordHash != "" {
		if !s.requireSecurityAuth(w, r) {
			return
		}
	}

	var body struct {
		Language             string `json:"language"`
		Theme                string `json:"theme"`
		UserName             string `json:"user_name"`
		SecurityPassword     string `json:"security_password"`
		SkipPassword         bool   `json:"skip_password"`
		KeepExistingPassword bool   `json:"keep_existing_password"`
		Network              *struct {
			Mode               string `json:"mode"`
			ProxyType          string `json:"proxy_type"`
			ProxyURL           string `json:"proxy_url"`
			GitHubReverseProxy string `json:"github_reverse_proxy"`
		} `json:"network"`
	}
	if err := json.NewDecoder(r.Body).Decode(&body); err != nil {
		writeErr(w, http.StatusBadRequest, "invalid setup payload")
		return
	}

	if body.Language != "" {
		if _, err := s.loader.LoadLanguage(body.Language); err == nil {
			mainCfg.Defaults.Language = body.Language
			lCfg := s.cfgMgr.GetLanguages()
			lCfg.Default = body.Language
			_ = s.cfgMgr.SaveLanguages(lCfg)
		}
	}
	if body.Theme != "" {
		themes, _ := s.loader.LoadThemes()
		for _, th := range themes {
			if th.ID == body.Theme {
				mainCfg.Defaults.Theme = body.Theme
				tCfg := s.cfgMgr.GetThemes()
				tCfg.Active = body.Theme
				_ = s.cfgMgr.SaveThemes(tCfg)
				break
			}
		}
	}
	if body.Network != nil {
		m := strings.ToLower(strings.TrimSpace(body.Network.Mode))
		if m == "online" || m == "offline" {
			mainCfg.Network.Mode = m
		}
		if body.Network.ProxyType != "" {
			mainCfg.Network.ProxyType = strings.ToLower(strings.TrimSpace(body.Network.ProxyType))
		}
		mainCfg.Network.ProxyURL = strings.TrimSpace(body.Network.ProxyURL)
		if body.Network.GitHubReverseProxy != "" || body.Network.ProxyType != "" {
			mainCfg.Network.GitHubReverseProxy = strings.TrimSpace(body.Network.GitHubReverseProxy)
		}
	}

	if trimmedName := strings.TrimSpace(body.UserName); trimmedName != "" {
		mainCfg.Defaults.UserName = trimmedName
	}

	var issuedCookie *http.Cookie
	if !body.SkipPassword && strings.TrimSpace(body.SecurityPassword) != "" {
		hash, err := security.HashPassword(body.SecurityPassword)
		if err != nil {
			writeErr(w, http.StatusBadRequest, err.Error())
			return
		}
		mainCfg.Security.PasswordHash = hash
		if mainCfg.Security.SessionKey == "" {
			if key, err := security.EnsureSessionKey(s.cfgMgr); err == nil {
				mainCfg.Security.SessionKey = key
			}
		}
		if mainCfg.Security.SessionKey != "" {
			if c, _, err := security.IssueAuthCookie(mainCfg.Security.SessionKey, time.Now()); err == nil {
				issuedCookie = c
			}
		}
	} else if body.SkipPassword && !body.KeepExistingPassword {
		mainCfg.Security.PasswordHash = ""
		issuedCookie = security.ClearAuthCookie()
	}

	mainCfg.Initialized = true
	if err := s.cfgMgr.SaveMain(mainCfg); err != nil {
		writeErr(w, http.StatusInternalServerError, err.Error())
		return
	}
	if issuedCookie != nil {
		http.SetCookie(w, issuedCookie)
	}
	writeJSON(w, http.StatusOK, map[string]any{
		"status": "ok",
		"main":   mainCfg.Sanitized(),
	})
}

func (s *Server) handleSetupReset(w http.ResponseWriter, r *http.Request) {
	mainCfg := s.cfgMgr.GetMain()
	if !mainCfg.Defaults.DeveloperMode {
		writeErr(w, http.StatusForbidden, "Developer Mode is required to reload setup wizard")
		return
	}
	if mainCfg.Security.PasswordHash != "" && !s.requireSecurityAuth(w, r) {
		return
	}
	mainCfg.Initialized = false
	if err := s.cfgMgr.SaveMain(mainCfg); err != nil {
		writeErr(w, http.StatusInternalServerError, err.Error())
		return
	}
	writeJSON(w, http.StatusOK, map[string]any{
		"status":      "ok",
		"initialized": false,
	})
}

// --- Merchant Security Model Endpoints ---

func (s *Server) handleSecurityStatus(w http.ResponseWriter, r *http.Request) {
	mainCfg := s.cfgMgr.GetMain()
	hasPwd, unlocked, exp := s.authState(r)
	writeJSON(w, http.StatusOK, map[string]any{
		"enabled":         mainCfg.Security.Enabled,
		"plan_a":          mainCfg.Security.PlanA,
		"plan_b":          mainCfg.Security.PlanB,
		"developer_mode":  mainCfg.Defaults.DeveloperMode,
		"custom_security": mainCfg.Defaults.DeveloperMode && mainCfg.Defaults.DeveloperFeatures.CustomSecurity,
		"has_password":    hasPwd,
		"unlocked":        unlocked,
		"expires_at":      formatExpiry(exp),
	})
}

func (s *Server) handleSecurityUnlock(w http.ResponseWriter, r *http.Request) {
	s.limitBody(w, r)
	if !s.rateLimiter.Allow(r) {
		writeErr(w, http.StatusTooManyRequests, "too many attempts, please try again later")
		return
	}
	var body struct {
		Password string `json:"password"`
	}
	if err := json.NewDecoder(r.Body).Decode(&body); err != nil {
		writeErr(w, http.StatusBadRequest, "invalid payload")
		return
	}
	mainCfg := s.cfgMgr.GetMain()
	if mainCfg.Security.PasswordHash == "" {
		writeJSON(w, http.StatusOK, map[string]any{
			"status":       "ok",
			"has_password": false,
			"unlocked":     true,
		})
		return
	}
	if !security.VerifyPassword(mainCfg.Security.PasswordHash, body.Password) {
		writeErr(w, http.StatusUnauthorized, "invalid security password")
		return
	}
	key, err := security.EnsureSessionKey(s.cfgMgr)
	if err != nil {
		writeErr(w, http.StatusInternalServerError, err.Error())
		return
	}
	cookie, exp, err := security.IssueAuthCookie(key, time.Now())
	if err != nil {
		writeErr(w, http.StatusInternalServerError, err.Error())
		return
	}
	http.SetCookie(w, cookie)
	writeJSON(w, http.StatusOK, map[string]any{
		"status":       "ok",
		"has_password": true,
		"unlocked":     true,
		"expires_at":   formatExpiry(exp),
	})
}

func (s *Server) handleSecurityLock(w http.ResponseWriter, _ *http.Request) {
	http.SetCookie(w, security.ClearAuthCookie())
	writeJSON(w, http.StatusOK, map[string]any{
		"status":   "ok",
		"unlocked": false,
	})
}

func (s *Server) handleSecurityPassword(w http.ResponseWriter, r *http.Request) {
	s.limitBody(w, r)
	var body struct {
		CurrentPassword string `json:"current_password"`
		NewPassword     string `json:"new_password"`
		Clear           bool   `json:"clear"`
	}
	if err := json.NewDecoder(r.Body).Decode(&body); err != nil {
		writeErr(w, http.StatusBadRequest, "invalid payload")
		return
	}

	mainCfg := s.cfgMgr.GetMain()
	hasPwd, unlocked, _ := s.authState(r)
	if hasPwd {
		if body.CurrentPassword != "" {
			if !security.VerifyPassword(mainCfg.Security.PasswordHash, body.CurrentPassword) {
				writeErr(w, http.StatusUnauthorized, "current security password is incorrect")
				return
			}
		} else if !unlocked {
			writeJSON(w, http.StatusUnauthorized, map[string]any{
				"error": "current security password or active session required",
				"code":  "AUTH_REQUIRED",
			})
			return
		}
	}

	if body.Clear {
		mainCfg.Security.PasswordHash = ""
		if err := s.cfgMgr.SaveMain(mainCfg); err != nil {
			writeErr(w, http.StatusInternalServerError, err.Error())
			return
		}
		http.SetCookie(w, security.ClearAuthCookie())
		writeJSON(w, http.StatusOK, map[string]any{
			"status":       "ok",
			"has_password": false,
			"unlocked":     true,
		})
		return
	}

	if strings.TrimSpace(body.NewPassword) == "" {
		writeErr(w, http.StatusBadRequest, "new_password cannot be empty")
		return
	}
	hash, err := security.HashPassword(body.NewPassword)
	if err != nil {
		writeErr(w, http.StatusBadRequest, err.Error())
		return
	}
	key, err := security.EnsureSessionKey(s.cfgMgr)
	if err != nil {
		writeErr(w, http.StatusInternalServerError, err.Error())
		return
	}
	mainCfg = s.cfgMgr.GetMain()
	mainCfg.Security.PasswordHash = hash
	mainCfg.Security.SessionKey = key
	if err := s.cfgMgr.SaveMain(mainCfg); err != nil {
		writeErr(w, http.StatusInternalServerError, err.Error())
		return
	}
	cookie, exp, err := security.IssueAuthCookie(key, time.Now())
	if err != nil {
		writeErr(w, http.StatusInternalServerError, err.Error())
		return
	}
	http.SetCookie(w, cookie)
	writeJSON(w, http.StatusOK, map[string]any{
		"status":       "ok",
		"has_password": true,
		"unlocked":     true,
		"expires_at":   formatExpiry(exp),
	})
}

func (s *Server) handleListThemes(w http.ResponseWriter, _ *http.Request) {
	themes, err := s.loader.LoadThemes()
	if err != nil {
		writeErr(w, http.StatusInternalServerError, err.Error())
		return
	}
	tCfg := s.cfgMgr.GetThemes()
	writeJSON(w, http.StatusOK, map[string]any{
		"active": tCfg.Active,
		"themes": themes,
	})
}

func (s *Server) handleActivateTheme(w http.ResponseWriter, r *http.Request) {
	s.limitBody(w, r)
	var body struct {
		Theme string `json:"theme"`
	}
	if err := json.NewDecoder(r.Body).Decode(&body); err != nil || body.Theme == "" {
		writeErr(w, http.StatusBadRequest, "theme is required")
		return
	}
	if s.planBEnabled() && !security.ValidateSafeID(body.Theme) {
		writeErr(w, http.StatusBadRequest, "Merchant Security (Plan B): invalid theme id")
		return
	}
	themes, _ := s.loader.LoadThemes()
	found := false
	var names []string
	for _, t := range themes {
		names = append(names, t.ID)
		if t.ID == body.Theme {
			found = true
		}
	}
	if !found {
		writeErr(w, http.StatusNotFound, "theme not found")
		return
	}
	tCfg := s.cfgMgr.GetThemes()
	tCfg.Active = body.Theme
	tCfg.Registered = names
	if err := s.cfgMgr.SaveThemes(tCfg); err != nil {
		writeErr(w, http.StatusInternalServerError, err.Error())
		return
	}
	mainCfg := s.cfgMgr.GetMain()
	mainCfg.Defaults.Theme = body.Theme
	_ = s.cfgMgr.SaveMain(mainCfg)

	writeJSON(w, http.StatusOK, map[string]any{"status": "ok", "active": body.Theme})
}

func (s *Server) handleListLanguages(w http.ResponseWriter, _ *http.Request) {
	packs, err := s.loader.LoadLanguages()
	if err != nil {
		writeErr(w, http.StatusInternalServerError, err.Error())
		return
	}
	lCfg := s.cfgMgr.GetLanguages()
	var items []map[string]any
	for _, p := range packs {
		items = append(items, map[string]any{
			"code":    p.Code,
			"name":    p.Name,
			"author":  p.Author,
			"version": p.Version,
		})
	}
	if items == nil {
		items = []map[string]any{}
	}
	writeJSON(w, http.StatusOK, map[string]any{
		"active":    lCfg.Default,
		"languages": items,
	})
}

func (s *Server) handleGetLanguage(w http.ResponseWriter, r *http.Request) {
	code := r.PathValue("code")
	if s.planBEnabled() && !security.ValidateSafeID(code) {
		writeErr(w, http.StatusBadRequest, "Merchant Security (Plan B): invalid language code")
		return
	}
	pack, err := s.loader.LoadLanguage(code)
	if err != nil {
		writeErr(w, http.StatusNotFound, "language pack not found")
		return
	}
	writeJSON(w, http.StatusOK, pack)
}

func (s *Server) handleActivateLanguage(w http.ResponseWriter, r *http.Request) {
	s.limitBody(w, r)
	var body struct {
		Language string `json:"language"`
	}
	if err := json.NewDecoder(r.Body).Decode(&body); err != nil || body.Language == "" {
		writeErr(w, http.StatusBadRequest, "language is required")
		return
	}
	if s.planBEnabled() && !security.ValidateSafeID(body.Language) {
		writeErr(w, http.StatusBadRequest, "Merchant Security (Plan B): invalid language code")
		return
	}
	if _, err := s.loader.LoadLanguage(body.Language); err != nil {
		writeErr(w, http.StatusNotFound, "language pack not found")
		return
	}
	lCfg := s.cfgMgr.GetLanguages()
	lCfg.Default = body.Language
	if err := s.cfgMgr.SaveLanguages(lCfg); err != nil {
		writeErr(w, http.StatusInternalServerError, err.Error())
		return
	}
	mainCfg := s.cfgMgr.GetMain()
	mainCfg.Defaults.Language = body.Language
	_ = s.cfgMgr.SaveMain(mainCfg)

	writeJSON(w, http.StatusOK, map[string]any{"status": "ok", "active": body.Language})
}

func (s *Server) handleListPackages(w http.ResponseWriter, _ *http.Request) {
	pkgs, err := s.loader.LoadCodePackages()
	if err != nil {
		writeErr(w, http.StatusInternalServerError, err.Error())
		return
	}
	writeJSON(w, http.StatusOK, map[string]any{"packages": pkgs})
}

func draftKey(pkg, unit, lesson, mode string) string {
	base := fmt.Sprintf("%s/%s/%s", pkg, unit, lesson)
	if strings.EqualFold(strings.TrimSpace(mode), "underlying") {
		return base + ":underlying"
	}
	return base + ":user"
}

func (s *Server) handleGetLesson(w http.ResponseWriter, r *http.Request) {
	pkg := r.PathValue("pkg")
	unit := r.PathValue("unit")
	lesson := r.PathValue("lesson")
	if s.planBEnabled() && (!security.ValidateSafeID(pkg) || !security.ValidateSafeID(unit) || !security.ValidateSafeID(lesson)) {
		writeErr(w, http.StatusBadRequest, "Merchant Security (Plan B): invalid lesson identifier")
		return
	}
	detail, err := s.loader.LoadLessonDetail(pkg, unit, lesson)
	if err != nil {
		writeErr(w, http.StatusNotFound, "lesson not found")
		return
	}
	defaults := s.cfgMgr.GetMain().Defaults
	allowUnderlying := defaults.DeveloperMode && defaults.DeveloperFeatures.UnderlyingCode
	userDraft, hasUserDraft, _ := s.db.GetDraft(draftKey(pkg, unit, lesson, "user"))
	var underlyingDraft string
	var hasUnderlyingDraft bool
	if allowUnderlying {
		underlyingDraft, hasUnderlyingDraft, _ = s.db.GetDraft(draftKey(pkg, unit, lesson, "underlying"))
	} else {
		detail.Code = ""
	}
	writeJSON(w, http.StatusOK, map[string]any{
		"lesson":               detail,
		"has_draft":            hasUserDraft,
		"draft":                userDraft,
		"has_underlying_draft": hasUnderlyingDraft,
		"underlying_draft":     underlyingDraft,
	})
}

func (s *Server) handleExecute(w http.ResponseWriter, r *http.Request) {
	s.limitBody(w, r)
	if s.planBEnabled() && !s.rateLimiter.Allow(r) {
		writeErr(w, http.StatusTooManyRequests, "Merchant Security (Plan B): rate limit exceeded")
		return
	}
	var req runner.ExecuteRequest
	if err := json.NewDecoder(r.Body).Decode(&req); err != nil {
		writeErr(w, http.StatusBadRequest, "invalid execution request")
		return
	}
	if s.planBEnabled() {
		if (req.PackageID != "" && !security.ValidateSafeID(req.PackageID)) ||
			(req.UnitID != "" && !security.ValidateSafeID(req.UnitID)) ||
			(req.LessonID != "" && !security.ValidateSafeID(req.LessonID)) {
			writeErr(w, http.StatusBadRequest, "Merchant Security (Plan B): invalid package/unit/lesson identifier")
			return
		}
	}
	if strings.TrimSpace(req.Code) == "" && req.PackageID != "" && req.UnitID != "" && req.LessonID != "" {
		if detail, err := s.loader.LoadLessonDetail(req.PackageID, req.UnitID, req.LessonID); err == nil {
			if strings.EqualFold(req.CodeMode, "user") && detail.UserCode != "" {
				req.Code = detail.UserCode
			} else {
				req.Code = detail.Code
			}
			if req.Language == "" {
				req.Language = detail.Language
			}
			if len(req.InputArray) == 0 {
				req.InputArray = detail.DefaultInput
			}
		}
	}

	res := s.runner.Execute(r.Context(), req)

	// Persist run record to SQLite
	var inputParts []string
	for _, v := range req.InputArray {
		inputParts = append(inputParts, strconv.Itoa(v))
	}
	_ = s.db.RecordRun(database.RunHistoryRecord{
		PackageID:  req.PackageID,
		UnitID:     req.UnitID,
		LessonID:   req.LessonID,
		Language:   req.Language,
		Status:     res.Status,
		Engine:     res.Engine,
		StepCount:  len(res.Steps),
		DurationMS: res.DurationMS,
		InputData:  strings.Join(inputParts, ","),
		ErrorMsg:   res.Stderr,
	})

	writeJSON(w, http.StatusOK, res)
}

func (s *Server) handleListHistory(w http.ResponseWriter, r *http.Request) {
	limit, _ := strconv.Atoi(r.URL.Query().Get("limit"))
	items, err := s.db.ListRunHistory(limit)
	if err != nil {
		writeErr(w, http.StatusInternalServerError, err.Error())
		return
	}
	writeJSON(w, http.StatusOK, map[string]any{"history": items})
}

func (s *Server) handleClearHistory(w http.ResponseWriter, _ *http.Request) {
	if err := s.db.ClearRunHistory(); err != nil {
		writeErr(w, http.StatusInternalServerError, err.Error())
		return
	}
	writeJSON(w, http.StatusOK, map[string]any{"status": "ok"})
}

func (s *Server) handleListProgress(w http.ResponseWriter, _ *http.Request) {
	items, err := s.db.ListProgress()
	if err != nil {
		writeErr(w, http.StatusInternalServerError, err.Error())
		return
	}
	writeJSON(w, http.StatusOK, map[string]any{"progress": items})
}

func (s *Server) handleGetDraft(w http.ResponseWriter, r *http.Request) {
	pkg, unit, lesson := r.PathValue("pkg"), r.PathValue("unit"), r.PathValue("lesson")
	if s.planBEnabled() && (!security.ValidateSafeID(pkg) || !security.ValidateSafeID(unit) || !security.ValidateSafeID(lesson)) {
		writeErr(w, http.StatusBadRequest, "Merchant Security (Plan B): invalid draft identifier")
		return
	}
	mode := r.URL.Query().Get("mode")
	key := draftKey(pkg, unit, lesson, mode)
	code, ok, err := s.db.GetDraft(key)
	if err != nil {
		writeErr(w, http.StatusInternalServerError, err.Error())
		return
	}
	writeJSON(w, http.StatusOK, map[string]any{"exists": ok, "code": code})
}

func (s *Server) handleSaveDraft(w http.ResponseWriter, r *http.Request) {
	s.limitBody(w, r)
	pkg, unit, lesson := r.PathValue("pkg"), r.PathValue("unit"), r.PathValue("lesson")
	if s.planBEnabled() && (!security.ValidateSafeID(pkg) || !security.ValidateSafeID(unit) || !security.ValidateSafeID(lesson)) {
		writeErr(w, http.StatusBadRequest, "Merchant Security (Plan B): invalid draft identifier")
		return
	}
	mode := r.URL.Query().Get("mode")
	var body struct {
		Code string `json:"code"`
		Mode string `json:"mode"`
	}
	if err := json.NewDecoder(r.Body).Decode(&body); err != nil {
		writeErr(w, http.StatusBadRequest, "invalid payload")
		return
	}
	if mode == "" {
		mode = body.Mode
	}
	key := draftKey(pkg, unit, lesson, mode)
	if err := s.db.SaveDraft(key, body.Code); err != nil {
		writeErr(w, http.StatusInternalServerError, err.Error())
		return
	}
	writeJSON(w, http.StatusOK, map[string]any{"status": "ok"})
}

func (s *Server) handleDeleteDraft(w http.ResponseWriter, r *http.Request) {
	pkg, unit, lesson := r.PathValue("pkg"), r.PathValue("unit"), r.PathValue("lesson")
	if s.planBEnabled() && (!security.ValidateSafeID(pkg) || !security.ValidateSafeID(unit) || !security.ValidateSafeID(lesson)) {
		writeErr(w, http.StatusBadRequest, "Merchant Security (Plan B): invalid draft identifier")
		return
	}
	mode := r.URL.Query().Get("mode")
	key := draftKey(pkg, unit, lesson, mode)
	if err := s.db.DeleteDraft(key); err != nil {
		writeErr(w, http.StatusInternalServerError, err.Error())
		return
	}
	writeJSON(w, http.StatusOK, map[string]any{"status": "ok"})
}

func (s *Server) handleListExtensions(w http.ResponseWriter, _ *http.Request) {
	exts, err := s.loader.LoadExtensions()
	if err != nil {
		writeErr(w, http.StatusInternalServerError, err.Error())
		return
	}
	for i := range exts {
		if val, ok, _ := s.db.GetSetting("ext.enabled." + exts[i].ID); ok {
			exts[i].Enabled = val == "true"
		}
	}
	writeJSON(w, http.StatusOK, map[string]any{"extensions": exts})
}

func (s *Server) handleToggleExtension(w http.ResponseWriter, r *http.Request) {
	s.limitBody(w, r)
	id := r.PathValue("id")
	if s.planBEnabled() && !security.ValidateSafeID(id) {
		writeErr(w, http.StatusBadRequest, "Merchant Security (Plan B): invalid extension id")
		return
	}
	id = filepath.Base(id)
	var body struct {
		Enabled bool `json:"enabled"`
	}
	if err := json.NewDecoder(r.Body).Decode(&body); err != nil {
		writeErr(w, http.StatusBadRequest, "invalid payload")
		return
	}
	if err := s.db.SetSetting("ext.enabled."+id, strconv.FormatBool(body.Enabled)); err != nil {
		writeErr(w, http.StatusInternalServerError, err.Error())
		return
	}
	writeJSON(w, http.StatusOK, map[string]any{"status": "ok", "id": id, "enabled": body.Enabled})
}

func (s *Server) handleGetExtensionKV(w http.ResponseWriter, r *http.Request) {
	id := r.PathValue("id")
	if s.planBEnabled() && !security.ValidateSafeID(id) {
		writeErr(w, http.StatusBadRequest, "Merchant Security (Plan B): invalid extension id")
		return
	}
	id = filepath.Base(id)
	key := r.URL.Query().Get("key")
	if key == "" {
		writeErr(w, http.StatusBadRequest, "key query param required")
		return
	}
	val, ok, err := s.db.GetExtKV(id, key)
	if err != nil {
		writeErr(w, http.StatusInternalServerError, err.Error())
		return
	}
	writeJSON(w, http.StatusOK, map[string]any{"exists": ok, "key": key, "value": val})
}

func (s *Server) handleSetExtensionKV(w http.ResponseWriter, r *http.Request) {
	s.limitBody(w, r)
	id := r.PathValue("id")
	if s.planBEnabled() && !security.ValidateSafeID(id) {
		writeErr(w, http.StatusBadRequest, "Merchant Security (Plan B): invalid extension id")
		return
	}
	id = filepath.Base(id)
	var body struct {
		Key   string `json:"key"`
		Value string `json:"value"`
	}
	if err := json.NewDecoder(r.Body).Decode(&body); err != nil || body.Key == "" {
		writeErr(w, http.StatusBadRequest, "key and value required")
		return
	}
	if err := s.db.SetExtKV(id, body.Key, body.Value); err != nil {
		writeErr(w, http.StatusInternalServerError, err.Error())
		return
	}
	writeJSON(w, http.StatusOK, map[string]any{"status": "ok"})
}

func (s *Server) handleListDocuments(w http.ResponseWriter, _ *http.Request) {
	docs, err := s.loader.LoadDocuments()
	if err != nil {
		writeErr(w, http.StatusInternalServerError, err.Error())
		return
	}
	writeJSON(w, http.StatusOK, map[string]any{"documents": docs})
}

func (s *Server) handleGetDocument(w http.ResponseWriter, r *http.Request) {
	id := r.PathValue("id")
	if s.planBEnabled() && !security.ValidateSafeID(id) {
		writeErr(w, http.StatusBadRequest, "Merchant Security (Plan B): invalid document id")
		return
	}
	doc, err := s.loader.LoadDocument(id)
	if err != nil {
		writeErr(w, http.StatusNotFound, "document not found")
		return
	}
	writeJSON(w, http.StatusOK, doc)
}

func writeJSON(w http.ResponseWriter, status int, payload any) {
	w.Header().Set("Content-Type", "application/json; charset=utf-8")
	w.WriteHeader(status)
	enc := json.NewEncoder(w)
	enc.SetEscapeHTML(false)
	_ = enc.Encode(payload)
}

func writeErr(w http.ResponseWriter, status int, msg string) {
	writeJSON(w, status, map[string]any{"error": msg})
}

func withJSONRecovery(next http.Handler) http.Handler {
	return http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		defer func() {
			if rec := recover(); rec != nil {
				_, _ = fmt.Fprintf(os.Stderr, "[webapi] panic recovered: %v\n", rec)
				writeErr(w, http.StatusInternalServerError, "internal server error")
			}
		}()
		next.ServeHTTP(w, r)
	})
}
