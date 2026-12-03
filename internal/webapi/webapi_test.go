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
	t.Cleanup(func() { _ = db.Close() })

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

	// 3. Themes & Languages & Documents & Extensions
	for _, ep := range []string{"/api/themes", "/api/languages", "/api/languages/zh_cn", "/api/documents", "/api/documents/web_api", "/api/extensions", "/api/system/info"} {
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
