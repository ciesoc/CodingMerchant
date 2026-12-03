package security

import (
	"net/http"
	"net/http/httptest"
	"path/filepath"
	"testing"
	"time"
)

func TestPasswordHashingAndVerify(t *testing.T) {
	if _, err := HashPassword(""); err == nil {
		t.Fatalf("expected error for empty password")
	}
	hash, err := HashPassword("Merchant#2026")
	if err != nil {
		t.Fatalf("HashPassword failed: %v", err)
	}
	if !VerifyPassword(hash, "Merchant#2026") {
		t.Fatalf("expected VerifyPassword to succeed")
	}
	if VerifyPassword(hash, "wrong-password") {
		t.Fatalf("expected VerifyPassword to reject wrong password")
	}
}

func TestAuthCookieThreeHourTTL(t *testing.T) {
	secret := "0123456789abcdef0123456789abcdef0123456789abcdef0123456789abcdef"
	now := time.Unix(1764720000, 0)

	cookie, exp, err := IssueAuthCookie(secret, now)
	if err != nil {
		t.Fatalf("IssueAuthCookie failed: %v", err)
	}
	if exp.Sub(now) != 3*time.Hour {
		t.Fatalf("expected 3h TTL, got %v", exp.Sub(now))
	}
	if !cookie.HttpOnly {
		t.Fatalf("expected HttpOnly cookie")
	}

	req := httptest.NewRequest(http.MethodGet, "/api/config", nil)
	req.AddCookie(cookie)

	if ok, _ := VerifyAuthCookie(req, secret, now.Add(2*time.Hour+59*time.Minute)); !ok {
		t.Fatalf("expected cookie valid before 3h expiry")
	}
	if ok, _ := VerifyAuthCookie(req, secret, now.Add(3*time.Hour+1*time.Second)); ok {
		t.Fatalf("expected cookie expired after 3h")
	}

	tampered := &http.Cookie{Name: AuthCookieName, Value: cookie.Value + "ff"}
	reqTampered := httptest.NewRequest(http.MethodGet, "/api/config", nil)
	reqTampered.AddCookie(tampered)
	if ok, _ := VerifyAuthCookie(reqTampered, secret, now.Add(time.Minute)); ok {
		t.Fatalf("expected tampered cookie to fail")
	}
}

func TestPlanAValidateCode(t *testing.T) {
	// Go
	if err := ValidateCode("go", "package main\nimport \"fmt\"\nfunc main(){fmt.Println(1)}"); err != nil {
		t.Fatalf("expected safe Go code allowed, got %v", err)
	}
	if err := ValidateCode("go", "package main\nimport \"os/exec\"\nfunc main(){_ = exec.Command(\"cmd\")}"); err == nil {
		t.Fatalf("expected Go os/exec blocked")
	}

	// Python
	if err := ValidateCode("python", "def sort(arr):\n  return sorted(arr)\n"); err != nil {
		t.Fatalf("expected safe Python code allowed, got %v", err)
	}
	if err := ValidateCode("python", "import os\nos.system('whoami')"); err == nil {
		t.Fatalf("expected Python import os blocked")
	}

	// JS
	if err := ValidateCode("js", "function swap(a, i, j){ const t=a[i]; a[i]=a[j]; a[j]=t; }"); err != nil {
		t.Fatalf("expected safe JS code allowed, got %v", err)
	}
	if err := ValidateCode("js", "const fs = require('fs');"); err == nil {
		t.Fatalf("expected JS require blocked")
	}

	// C++
	if err := ValidateCode("cpp", "#include <vector>\n#include <algorithm>\nvoid f(std::vector<int>& a){ std::sort(a.begin(), a.end()); }"); err != nil {
		t.Fatalf("expected safe C++ code allowed, got %v", err)
	}
	if err := ValidateCode("cpp", "#include <filesystem>\nint main(){ system(\"ls\"); }"); err == nil {
		t.Fatalf("expected C++ <filesystem> / system blocked")
	}
}

func TestPlanBSafeIDAndRateLimiter(t *testing.T) {
	if !ValidateSafeID("cpp_standard") || !ValidateSafeID("01_bubble_sort") {
		t.Fatalf("expected valid IDs accepted")
	}
	for _, bad := range []string{"", "../etc", "a/b", `a\b`, "a..b", "bad id"} {
		if ValidateSafeID(bad) {
			t.Fatalf("expected invalid ID %q rejected", bad)
		}
	}

	base := filepath.Join("root", "resources")
	if !ValidateWithinBase(base, filepath.Join(base, "codes", "cpp")) {
		t.Fatalf("expected path inside base accepted")
	}
	if ValidateWithinBase(base, filepath.Join(base, "..", "configs", "main.json")) {
		t.Fatalf("expected traversal path rejected")
	}

	rl := NewRateLimiter(2, time.Minute)
	req := httptest.NewRequest(http.MethodPost, "/api/runner/execute", nil)
	req.RemoteAddr = "127.0.0.1:50001"
	if !rl.Allow(req) || !rl.Allow(req) {
		t.Fatalf("expected first two requests allowed")
	}
	if rl.Allow(req) {
		t.Fatalf("expected third request rate-limited")
	}
}
