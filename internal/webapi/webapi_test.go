package webapi

import (
	"bytes"
	"encoding/json"
	"net/http"
	"net/http/httptest"
	"path/filepath"
	"testing"

	"CodingMerchant/internal/bootstrap"
	"CodingMerchant/internal/loader"
	"CodingMerchant/internal/runner"
)

func setupTestHandler(t *testing.T) http.Handler {
	t.Helper()
	rootDir, err := filepath.Abs(filepath.Join("..", ".."))
	if err != nil {
		t.Fatal(err)
	}
	_, cfgMgr, db, err := bootstrap.Ensure(rootDir)
	if err != nil {
		t.Fatalf("bootstrap.Ensure failed: %v", err)
	}
	origCfg := cfgMgr.GetMain()
	t.Cleanup(func() {
		_ = cfgMgr.SaveMain(origCfg)
		_ = db.Close()
	})

	testCfg := origCfg
	testCfg.Initialized = true
	testCfg.Security.PasswordHash = ""
	if err := cfgMgr.SaveMain(testCfg); err != nil {
		t.Fatalf("save testCfg failed: %v", err)
	}

	ldr := loader.New(rootDir)
	run := runner.New(rootDir, cfgMgr)
	srv := NewServer(rootDir, cfgMgr, db, ldr, run)
	return srv.Handler()
}

func TestWebAPIEndpoints(t *testing.T) {
	h := setupTestHandler(t)

	// 1. Health
	rec := httptest.NewRecorder()
	req := httptest.NewRequest("GET", "/api/health", nil)
	h.ServeHTTP(rec, req)
	if rec.Code != http.StatusOK {
		t.Fatalf("GET /api/health status = %d", rec.Code)
	}

	// 2. Packages
	rec = httptest.NewRecorder()
	req = httptest.NewRequest("GET", "/api/packages", nil)
	h.ServeHTTP(rec, req)
	if rec.Code != http.StatusOK {
		t.Fatalf("GET /api/packages status = %d", rec.Code)
	}
	var pkgBody struct {
		Packages []loader.CodePackage `json:"packages"`
	}
	if err := json.Unmarshal(rec.Body.Bytes(), &pkgBody); err != nil {
		t.Fatal(err)
	}
	if len(pkgBody.Packages) == 0 {
		t.Fatalf("expected at least 1 code package")
	}

	// 3. Themes & Languages & Documents & Extensions & Static Pages/Assets
	for _, ep := range []string{"/api/themes", "/api/languages", "/api/languages/zh_cn", "/api/documents", "/api/documents/web_api", "/api/extensions", "/api/system/info", "/assets/logo.jpg", "/favicon.ico", "/settings", "/about"} {
		rec = httptest.NewRecorder()
		req = httptest.NewRequest("GET", ep, nil)
		h.ServeHTTP(rec, req)
		if rec.Code != http.StatusOK {
			t.Fatalf("GET %s returned %d: %s", ep, rec.Code, rec.Body.String())
		}
	}

	// 4. Execute C++ Bubble Sort
	payload, _ := json.Marshal(map[string]any{
		"package_id":  "cpp_standard",
		"unit_id":     "01_sorting",
		"lesson_id":   "01_bubble_sort",
		"language":    "C++",
		"input_array": []int{9, 3, 7, 1},
	})
	rec = httptest.NewRecorder()
	req = httptest.NewRequest("POST", "/api/runner/execute", bytes.NewReader(payload))
	h.ServeHTTP(rec, req)
	if rec.Code != http.StatusOK {
		t.Fatalf("POST /api/runner/execute returned %d: %s", rec.Code, rec.Body.String())
	}
	var execRes runner.ExecuteResult
	if err := json.Unmarshal(rec.Body.Bytes(), &execRes); err != nil {
		t.Fatal(err)
	}
	if execRes.Status != "ok" || len(execRes.Steps) == 0 {
		t.Fatalf("unexpected execute result: status=%s steps=%d stderr=%s", execRes.Status, len(execRes.Steps), execRes.Stderr)
	}
}

func TestDeveloperModeAndUserCodeAPI(t *testing.T) {
	h := setupTestHandler(t)

	// Ensure developer_mode=false hides underlying code in GET lesson
	falsePayload, _ := json.Marshal(map[string]any{"developer_mode": false})
	rec := httptest.NewRecorder()
	req := httptest.NewRequest("PUT", "/api/config", bytes.NewReader(falsePayload))
	h.ServeHTTP(rec, req)
	if rec.Code != http.StatusOK {
		t.Fatalf("PUT /api/config false failed: %d", rec.Code)
	}

	rec = httptest.NewRecorder()
	req = httptest.NewRequest("GET", "/api/packages/cpp_standard/lessons/01_sorting/01_bubble_sort", nil)
	h.ServeHTTP(rec, req)
	if rec.Code != http.StatusOK {
		t.Fatalf("GET lesson failed: %d", rec.Code)
	}
	var lessonResp struct {
		Lesson loader.LessonDetail `json:"lesson"`
	}
	if err := json.Unmarshal(rec.Body.Bytes(), &lessonResp); err != nil {
		t.Fatal(err)
	}
	if lessonResp.Lesson.UserCode == "" {
		t.Fatalf("expected non-empty user_code")
	}
	if lessonResp.Lesson.Code != "" {
		t.Fatalf("expected underlying code to be hidden when developer_mode is false")
	}
	if len(lessonResp.Lesson.LineMap["compare"]) == 0 {
		t.Fatalf("expected line_map compare lines to be populated")
	}

	// Enable developer_mode=true -> underlying code becomes available
	truePayload, _ := json.Marshal(map[string]any{"developer_mode": true})
	rec = httptest.NewRecorder()
	req = httptest.NewRequest("PUT", "/api/config", bytes.NewReader(truePayload))
	h.ServeHTTP(rec, req)
	if rec.Code != http.StatusOK {
		t.Fatalf("PUT /api/config true failed: %d", rec.Code)
	}

	rec = httptest.NewRecorder()
	req = httptest.NewRequest("GET", "/api/packages/cpp_standard/lessons/01_sorting/01_bubble_sort", nil)
	h.ServeHTTP(rec, req)
	if err := json.Unmarshal(rec.Body.Bytes(), &lessonResp); err != nil {
		t.Fatal(err)
	}
	if lessonResp.Lesson.Code == "" {
		t.Fatalf("expected underlying code when developer_mode is true")
	}

	// Partial update: disable only underlying_code while keeping developer_mode=true
	disableUnderlyingPayload, _ := json.Marshal(map[string]any{
		"developer_features": map[string]any{
			"underlying_code": false,
		},
	})
	rec = httptest.NewRecorder()
	req = httptest.NewRequest("PUT", "/api/config", bytes.NewReader(disableUnderlyingPayload))
	h.ServeHTTP(rec, req)
	if rec.Code != http.StatusOK {
		t.Fatalf("PUT partial developer_features failed: %d", rec.Code)
	}

	// Partial update on general_sandbox should preserve underlying_code=false and sqlite_maintenance=true
	disableGeneralPayload, _ := json.Marshal(map[string]any{
		"developer_features": map[string]any{
			"general_sandbox": false,
		},
	})
	rec = httptest.NewRecorder()
	req = httptest.NewRequest("PUT", "/api/config", bytes.NewReader(disableGeneralPayload))
	h.ServeHTTP(rec, req)
	if rec.Code != http.StatusOK {
		t.Fatalf("PUT partial general_sandbox failed: %d", rec.Code)
	}
	var cfgResp struct {
		Main struct {
			Defaults struct {
				DeveloperMode     bool `json:"developer_mode"`
				DeveloperFeatures struct {
					UnderlyingCode    bool `json:"underlying_code"`
					GeneralSandbox    bool `json:"general_sandbox"`
					SQLiteMaintenance bool `json:"sqlite_maintenance"`
				} `json:"developer_features"`
			} `json:"defaults"`
		} `json:"main"`
	}
	if err := json.Unmarshal(rec.Body.Bytes(), &cfgResp); err != nil {
		t.Fatal(err)
	}
	feats := cfgResp.Main.Defaults.DeveloperFeatures
	if !cfgResp.Main.Defaults.DeveloperMode || feats.UnderlyingCode || feats.GeneralSandbox || !feats.SQLiteMaintenance {
		t.Fatalf("unexpected partial developer_features state: mode=%v features=%+v", cfgResp.Main.Defaults.DeveloperMode, feats)
	}

	rec = httptest.NewRecorder()
	req = httptest.NewRequest("GET", "/api/packages/cpp_standard/lessons/01_sorting/01_bubble_sort", nil)
	h.ServeHTTP(rec, req)
	if err := json.Unmarshal(rec.Body.Bytes(), &lessonResp); err != nil {
		t.Fatal(err)
	}
	if lessonResp.Lesson.Code != "" {
		t.Fatalf("expected underlying code hidden when developer_features.underlying_code is false")
	}

	// Execute in user mode without explicit code
	execPayload, _ := json.Marshal(map[string]any{
		"package_id":  "cpp_standard",
		"unit_id":     "01_sorting",
		"lesson_id":   "01_bubble_sort",
		"language":    "C++",
		"code_mode":   "user",
		"input_array": []int{5, 1, 4},
	})
	rec = httptest.NewRecorder()
	req = httptest.NewRequest("POST", "/api/runner/execute", bytes.NewReader(execPayload))
	h.ServeHTTP(rec, req)
	if rec.Code != http.StatusOK {
		t.Fatalf("POST execute user mode failed: %d", rec.Code)
	}
	var execRes runner.ExecuteResult
	if err := json.Unmarshal(rec.Body.Bytes(), &execRes); err != nil {
		t.Fatal(err)
	}
	if execRes.Status != "ok" || len(execRes.Steps) == 0 || execRes.Steps[0].Line == 0 {
		t.Fatalf("expected ok steps with line info, got %+v", execRes)
	}
}

func TestSetupWizardAndSecurityFlow(t *testing.T) {
	rootDir, err := filepath.Abs(filepath.Join("..", ".."))
	if err != nil {
		t.Fatal(err)
	}
	_, cfgMgr, db, err := bootstrap.Ensure(rootDir)
	if err != nil {
		t.Fatalf("bootstrap.Ensure failed: %v", err)
	}
	origCfg := cfgMgr.GetMain()
	t.Cleanup(func() {
		_ = cfgMgr.SaveMain(origCfg)
		_ = db.Close()
	})

	startCfg := origCfg
	startCfg.Initialized = false
	startCfg.Security.PasswordHash = ""
	startCfg.Security.Enabled = true
	startCfg.Security.PlanA = true
	startCfg.Security.PlanB = true
	startCfg.Defaults.DeveloperMode = false
	startCfg.Defaults.DeveloperFeatures.CustomSecurity = false
	if err := cfgMgr.SaveMain(startCfg); err != nil {
		t.Fatal(err)
	}

	ldr := loader.New(rootDir)
	run := runner.New(rootDir, cfgMgr)
	h := NewServer(rootDir, cfgMgr, db, ldr, run).Handler()

	// 1. Uninitialized -> /, /settings redirect to /setup; /setup returns 200
	for _, p := range []string{"/", "/settings", "/workspace", "/about"} {
		rec := httptest.NewRecorder()
		h.ServeHTTP(rec, httptest.NewRequest("GET", p, nil))
		if rec.Code != http.StatusFound || rec.Header().Get("Location") != "/setup" {
			t.Fatalf("GET %s when uninitialized expected 302 -> /setup, got %d %q", p, rec.Code, rec.Header().Get("Location"))
		}
	}
	rec := httptest.NewRecorder()
	h.ServeHTTP(rec, httptest.NewRequest("GET", "/setup", nil))
	if rec.Code != http.StatusOK {
		t.Fatalf("GET /setup when uninitialized expected 200, got %d", rec.Code)
	}

	// 2. Complete setup with password + user_name + network config
	completePayload, _ := json.Marshal(map[string]any{
		"language":          "zh_cn",
		"theme":             "MaterialYou",
		"user_name":         "Tester",
		"security_password": "secret-pass",
		"network": map[string]any{
			"mode":                 "online",
			"proxy_type":           "none",
			"github_reverse_proxy": "https://ghfast.top/",
		},
	})
	rec = httptest.NewRecorder()
	h.ServeHTTP(rec, httptest.NewRequest("POST", "/api/setup/complete", bytes.NewReader(completePayload)))
	if rec.Code != http.StatusOK {
		t.Fatalf("POST /api/setup/complete failed: %d %s", rec.Code, rec.Body.String())
	}
	if len(rec.Result().Cookies()) == 0 {
		t.Fatalf("expected 3h auth cookie issued on setup complete")
	}

	// Now / returns 200 and /setup redirects to /
	rec = httptest.NewRecorder()
	h.ServeHTTP(rec, httptest.NewRequest("GET", "/", nil))
	if rec.Code != http.StatusOK {
		t.Fatalf("GET / after setup expected 200, got %d", rec.Code)
	}

	// 3. Without cookie, protected mutations return 401
	devOnPayload, _ := json.Marshal(map[string]any{"developer_mode": true})
	rec = httptest.NewRecorder()
	h.ServeHTTP(rec, httptest.NewRequest("PUT", "/api/config", bytes.NewReader(devOnPayload)))
	if rec.Code != http.StatusUnauthorized {
		t.Fatalf("expected 401 when enabling developer_mode without cookie, got %d", rec.Code)
	}

	// 4. Wrong password rejected; correct password issues 3h cookie
	badUnlock, _ := json.Marshal(map[string]any{"password": "wrong"})
	rec = httptest.NewRecorder()
	h.ServeHTTP(rec, httptest.NewRequest("POST", "/api/security/unlock", bytes.NewReader(badUnlock)))
	if rec.Code != http.StatusUnauthorized {
		t.Fatalf("expected 401 for wrong password, got %d", rec.Code)
	}

	goodUnlock, _ := json.Marshal(map[string]any{"password": "secret-pass"})
	rec = httptest.NewRecorder()
	h.ServeHTTP(rec, httptest.NewRequest("POST", "/api/security/unlock", bytes.NewReader(goodUnlock)))
	if rec.Code != http.StatusOK {
		t.Fatalf("expected 200 for valid password unlock, got %d", rec.Code)
	}
	cookies := rec.Result().Cookies()
	if len(cookies) == 0 || cookies[0].MaxAge != 10800 {
		t.Fatalf("expected 3h (10800s) cm_sec_token cookie, got %+v", cookies)
	}
	authCookie := cookies[0]

	// 5. With 3h cookie, enable developer mode, verify custom_security gating
	req := httptest.NewRequest("PUT", "/api/config", bytes.NewReader(devOnPayload))
	req.AddCookie(authCookie)
	rec = httptest.NewRecorder()
	h.ServeHTTP(rec, req)
	if rec.Code != http.StatusOK {
		t.Fatalf("expected 200 enabling developer_mode with cookie, got %d: %s", rec.Code, rec.Body.String())
	}

	// Plan A toggle rejected while custom_security is false
	planAOff, _ := json.Marshal(map[string]any{"security": map[string]any{"plan_a": false}})
	req = httptest.NewRequest("PUT", "/api/config", bytes.NewReader(planAOff))
	req.AddCookie(authCookie)
	rec = httptest.NewRecorder()
	h.ServeHTTP(rec, req)
	if rec.Code != http.StatusForbidden {
		t.Fatalf("expected 403 toggling plan_a while custom_security is false, got %d", rec.Code)
	}

	// Enable custom_security -> Plan A toggle succeeds
	enableCustom, _ := json.Marshal(map[string]any{
		"developer_features": map[string]any{"custom_security": true},
		"security":           map[string]any{"plan_a": false},
	})
	req = httptest.NewRequest("PUT", "/api/config", bytes.NewReader(enableCustom))
	req.AddCookie(authCookie)
	rec = httptest.NewRecorder()
	h.ServeHTTP(rec, req)
	if rec.Code != http.StatusOK {
		t.Fatalf("expected 200 toggling plan_a with custom_security enabled, got %d: %s", rec.Code, rec.Body.String())
	}

	// Re-enable Plan A and verify Plan A blocks injection on /api/runner/execute
	enablePlanA, _ := json.Marshal(map[string]any{"security": map[string]any{"plan_a": true}})
	req = httptest.NewRequest("PUT", "/api/config", bytes.NewReader(enablePlanA))
	req.AddCookie(authCookie)
	rec = httptest.NewRecorder()
	h.ServeHTTP(rec, req)
	if rec.Code != http.StatusOK {
		t.Fatalf("expected 200 re-enabling plan_a, got %d", rec.Code)
	}

	injPayload, _ := json.Marshal(map[string]any{
		"language": "Go",
		"code":     "package main\nimport \"os/exec\"\nfunc main(){ _ = exec.Command(\"whoami\") }\n",
	})
	rec = httptest.NewRecorder()
	h.ServeHTTP(rec, httptest.NewRequest("POST", "/api/runner/execute", bytes.NewReader(injPayload)))
	if rec.Code != http.StatusOK {
		t.Fatalf("POST execute returned %d", rec.Code)
	}
	var execRes runner.ExecuteResult
	if err := json.Unmarshal(rec.Body.Bytes(), &execRes); err != nil {
		t.Fatal(err)
	}
	if execRes.Status != "security_blocked" {
		t.Fatalf("expected Plan A to block dangerous code, got status=%q stderr=%q", execRes.Status, execRes.Stderr)
	}

	// 6. Reload Setup Wizard preserves data and re-enforces /setup redirect
	req = httptest.NewRequest("POST", "/api/setup/reset", nil)
	req.AddCookie(authCookie)
	rec = httptest.NewRecorder()
	h.ServeHTTP(rec, req)
	if rec.Code != http.StatusOK {
		t.Fatalf("POST /api/setup/reset failed: %d %s", rec.Code, rec.Body.String())
	}
	afterReset := cfgMgr.GetMain()
	if afterReset.Initialized || afterReset.Defaults.UserName != "Tester" || afterReset.Security.PasswordHash == "" {
		t.Fatalf("expected setup reset to set initialized=false while keeping data, got %+v", afterReset.Sanitized())
	}
}
