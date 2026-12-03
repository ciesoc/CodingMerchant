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
)

type Server struct {
	rootDir   string
	startTime time.Time
	cfgMgr    *config.Manager
	db        *database.DB
	loader    *loader.Loader
	runner    *runner.Runner
}

func NewServer(rootDir string, cfgMgr *config.Manager, db *database.DB, ldr *loader.Loader, run *runner.Runner) *Server {
	return &Server{
		rootDir:   rootDir,
		startTime: time.Now(),
		cfgMgr:    cfgMgr,
		db:        db,
		loader:    ldr,
		runner:    run,
	}
}

func (s *Server) Handler() http.Handler {
	mux := http.NewServeMux()

	// API Routes
	mux.HandleFunc("GET /api/health", s.handleHealth)
	mux.HandleFunc("GET /api/system/info", s.handleSystemInfo)
	mux.HandleFunc("GET /api/config", s.handleGetConfig)
	mux.HandleFunc("PUT /api/config", s.handleUpdateConfig)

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

	// Clean HTML page routes
	mux.HandleFunc("GET /workspace", func(w http.ResponseWriter, r *http.Request) {
		http.ServeFile(w, r, filepath.Join(s.rootDir, "web", "workspace.html"))
	})
	mux.HandleFunc("GET /workspace.html", func(w http.ResponseWriter, r *http.Request) {
		http.ServeFile(w, r, filepath.Join(s.rootDir, "web", "workspace.html"))
	})
	mux.HandleFunc("GET /docs", func(w http.ResponseWriter, r *http.Request) {
		http.ServeFile(w, r, filepath.Join(s.rootDir, "web", "docs.html"))
	})
	mux.HandleFunc("GET /docs.html", func(w http.ResponseWriter, r *http.Request) {
		http.ServeFile(w, r, filepath.Join(s.rootDir, "web", "docs.html"))
	})
	mux.HandleFunc("GET /", func(w http.ResponseWriter, r *http.Request) {
		if r.URL.Path != "/" && r.URL.Path != "/index.html" {
			http.NotFound(w, r)
			return
		}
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

func (s *Server) handleHealth(w http.ResponseWriter, _ *http.Request) {
	mainCfg := s.cfgMgr.GetMain()
	writeJSON(w, http.StatusOK, map[string]any{
		"status":         "ok",
		"app":            mainCfg.App,
		"uptime_seconds": int64(time.Since(s.startTime).Seconds()),
	})
}

func (s *Server) handleSystemInfo(w http.ResponseWriter, _ *http.Request) {
	mainCfg := s.cfgMgr.GetMain()
	stats, _ := s.db.Stats()
	writeJSON(w, http.StatusOK, map[string]any{
		"app":            mainCfg.App,
		"port":           mainCfg.Server.Port,
		"os":             runtime.GOOS,
		"arch":           runtime.GOARCH,
		"platform":       config.PlatformArchKey(),
		"go_version":     runtime.Version(),
		"uptime_seconds": int64(time.Since(s.startTime).Seconds()),
		"toolchains":     s.runner.DetectToolchains(),
		"database":       stats,
		"defaults":       mainCfg.Defaults,
	})
}

func (s *Server) handleGetConfig(w http.ResponseWriter, _ *http.Request) {
	writeJSON(w, http.StatusOK, map[string]any{
		"main":      s.cfgMgr.GetMain(),
		"languages": s.cfgMgr.GetLanguages(),
		"themes":    s.cfgMgr.GetThemes(),
	})
}

func (s *Server) handleUpdateConfig(w http.ResponseWriter, r *http.Request) {
	var body struct {
		Theme    string `json:"theme"`
		Language string `json:"language"`
		Package  string `json:"package"`
	}
	if err := json.NewDecoder(r.Body).Decode(&body); err != nil {
		writeErr(w, http.StatusBadRequest, "invalid JSON payload")
		return
	}
	mainCfg := s.cfgMgr.GetMain()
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
	if err := s.cfgMgr.SaveMain(mainCfg); err != nil {
		writeErr(w, http.StatusInternalServerError, err.Error())
		return
	}
	writeJSON(w, http.StatusOK, map[string]any{"status": "ok", "main": mainCfg})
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
	var body struct {
		Theme string `json:"theme"`
	}
	if err := json.NewDecoder(r.Body).Decode(&body); err != nil || body.Theme == "" {
		writeErr(w, http.StatusBadRequest, "theme is required")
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
	pack, err := s.loader.LoadLanguage(code)
	if err != nil {
		writeErr(w, http.StatusNotFound, "language pack not found")
		return
	}
	writeJSON(w, http.StatusOK, pack)
}

func (s *Server) handleActivateLanguage(w http.ResponseWriter, r *http.Request) {
	var body struct {
		Language string `json:"language"`
	}
	if err := json.NewDecoder(r.Body).Decode(&body); err != nil || body.Language == "" {
		writeErr(w, http.StatusBadRequest, "language is required")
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

func (s *Server) handleGetLesson(w http.ResponseWriter, r *http.Request) {
	pkg := r.PathValue("pkg")
	unit := r.PathValue("unit")
	lesson := r.PathValue("lesson")
	detail, err := s.loader.LoadLessonDetail(pkg, unit, lesson)
	if err != nil {
		writeErr(w, http.StatusNotFound, "lesson not found")
		return
	}
	key := fmt.Sprintf("%s/%s/%s", pkg, unit, lesson)
	draft, hasDraft, _ := s.db.GetDraft(key)
	writeJSON(w, http.StatusOK, map[string]any{
		"lesson":    detail,
		"has_draft": hasDraft,
		"draft":     draft,
	})
}

func (s *Server) handleExecute(w http.ResponseWriter, r *http.Request) {
	var req runner.ExecuteRequest
	if err := json.NewDecoder(r.Body).Decode(&req); err != nil {
		writeErr(w, http.StatusBadRequest, "invalid execution request")
		return
	}
	if strings.TrimSpace(req.Code) == "" && req.PackageID != "" && req.UnitID != "" && req.LessonID != "" {
		if detail, err := s.loader.LoadLessonDetail(req.PackageID, req.UnitID, req.LessonID); err == nil {
			req.Code = detail.Code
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
	key := fmt.Sprintf("%s/%s/%s", r.PathValue("pkg"), r.PathValue("unit"), r.PathValue("lesson"))
	code, ok, err := s.db.GetDraft(key)
	if err != nil {
		writeErr(w, http.StatusInternalServerError, err.Error())
		return
	}
	writeJSON(w, http.StatusOK, map[string]any{"exists": ok, "code": code})
}

func (s *Server) handleSaveDraft(w http.ResponseWriter, r *http.Request) {
	key := fmt.Sprintf("%s/%s/%s", r.PathValue("pkg"), r.PathValue("unit"), r.PathValue("lesson"))
	var body struct {
		Code string `json:"code"`
	}
	if err := json.NewDecoder(r.Body).Decode(&body); err != nil {
		writeErr(w, http.StatusBadRequest, "invalid payload")
		return
	}
	if err := s.db.SaveDraft(key, body.Code); err != nil {
		writeErr(w, http.StatusInternalServerError, err.Error())
		return
	}
	writeJSON(w, http.StatusOK, map[string]any{"status": "ok"})
}

func (s *Server) handleDeleteDraft(w http.ResponseWriter, r *http.Request) {
	key := fmt.Sprintf("%s/%s/%s", r.PathValue("pkg"), r.PathValue("unit"), r.PathValue("lesson"))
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
	id := filepath.Base(r.PathValue("id"))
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
	id := filepath.Base(r.PathValue("id"))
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
	id := filepath.Base(r.PathValue("id"))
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
