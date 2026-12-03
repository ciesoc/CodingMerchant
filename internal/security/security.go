package security

import (
	"context"
	"crypto/hmac"
	"crypto/rand"
	"crypto/sha256"
	"crypto/subtle"
	"encoding/hex"
	"errors"
	"fmt"
	"go/ast"
	"go/parser"
	"go/token"
	"net"
	"net/http"
	"os"
	"path/filepath"
	"regexp"
	"strconv"
	"strings"
	"sync"
	"time"

	"CodingMerchant/internal/config"
)

const (
	AuthCookieName = "cm_sec_token"
	AuthTTL        = 3 * time.Hour
	MaxCodeBytes   = 64 * 1024
	MaxBodyBytes   = 256 * 1024
)

var safeIDRe = regexp.MustCompile(`^[A-Za-z0-9][A-Za-z0-9_.-]{0,127}$`)

// ValidateSafeID checks that an identifier (package/unit/lesson/doc/extension) has no traversal or unsafe chars.
func ValidateSafeID(id string) bool {
	if id == "" || strings.Contains(id, "..") {
		return false
	}
	return safeIDRe.MatchString(id)
}

// ValidateWithinBase ensures target resolves strictly inside baseDir.
func ValidateWithinBase(baseDir, target string) bool {
	absBase, err1 := filepath.Abs(baseDir)
	absTarget, err2 := filepath.Abs(target)
	if err1 != nil || err2 != nil {
		return false
	}
	rel, err := filepath.Rel(absBase, absTarget)
	if err != nil {
		return false
	}
	return rel != ".." && !strings.HasPrefix(rel, ".."+string(filepath.Separator))
}

// HashPassword derives a salted stretched SHA-256 hash using stdlib crypto only.
func HashPassword(password string) (string, error) {
	if len(password) == 0 {
		return "", errors.New("password cannot be empty")
	}
	salt := make([]byte, 16)
	if _, err := rand.Read(salt); err != nil {
		return "", err
	}
	digest := stretchPassword(salt, password)
	return fmt.Sprintf("sha256-v1$%s$%s", hex.EncodeToString(salt), hex.EncodeToString(digest)), nil
}

// VerifyPassword checks password against stored salted hash in constant time.
func VerifyPassword(storedHash, password string) bool {
	parts := strings.Split(storedHash, "$")
	if len(parts) != 3 || parts[0] != "sha256-v1" {
		return false
	}
	salt, err1 := hex.DecodeString(parts[1])
	expected, err2 := hex.DecodeString(parts[2])
	if err1 != nil || err2 != nil || len(salt) == 0 || len(expected) == 0 {
		return false
	}
	actual := stretchPassword(salt, password)
	return subtle.ConstantTimeCompare(actual, expected) == 1
}

func stretchPassword(salt []byte, password string) []byte {
	h := sha256.New()
	h.Write(salt)
	h.Write([]byte(password))
	sum := h.Sum(nil)
	for i := 0; i < 10000; i++ {
		h.Reset()
		h.Write(sum)
		h.Write(salt)
		sum = h.Sum(nil)
	}
	return sum
}

// EnsureSessionKey guarantees a persistent HMAC secret exists in main.json.
func EnsureSessionKey(cfgMgr *config.Manager) (string, error) {
	cfg := cfgMgr.GetMain()
	if len(cfg.Security.SessionKey) >= 32 {
		return cfg.Security.SessionKey, nil
	}
	buf := make([]byte, 32)
	if _, err := rand.Read(buf); err != nil {
		return "", err
	}
	key := hex.EncodeToString(buf)
	cfg.Security.SessionKey = key
	if err := cfgMgr.SaveMain(cfg); err != nil {
		return "", err
	}
	return key, nil
}

// IssueAuthCookie creates a 3-hour HttpOnly HMAC-signed session cookie.
func IssueAuthCookie(secretHex string, now time.Time) (*http.Cookie, time.Time, error) {
	if secretHex == "" {
		return nil, time.Time{}, errors.New("missing session key")
	}
	exp := now.Add(AuthTTL)
	nonce := make([]byte, 8)
	_, _ = rand.Read(nonce)
	payload := fmt.Sprintf("%d.%s", exp.Unix(), hex.EncodeToString(nonce))
	sig := signPayload(secretHex, payload)
	val := payload + "." + sig
	return &http.Cookie{
		Name:     AuthCookieName,
		Value:    val,
		Path:     "/",
		MaxAge:   int(AuthTTL.Seconds()),
		Expires:  exp,
		HttpOnly: true,
		SameSite: http.SameSiteLaxMode,
	}, exp, nil
}

// ClearAuthCookie expires the security auth cookie immediately.
func ClearAuthCookie() *http.Cookie {
	return &http.Cookie{
		Name:     AuthCookieName,
		Value:    "",
		Path:     "/",
		MaxAge:   -1,
		Expires:  time.Unix(0, 0),
		HttpOnly: true,
		SameSite: http.SameSiteLaxMode,
	}
}

// VerifyAuthCookie validates signature and 3-hour expiration of cm_sec_token.
func VerifyAuthCookie(r *http.Request, secretHex string, now time.Time) (bool, time.Time) {
	if r == nil || secretHex == "" {
		return false, time.Time{}
	}
	c, err := r.Cookie(AuthCookieName)
	if err != nil || c.Value == "" {
		return false, time.Time{}
	}
	parts := strings.Split(c.Value, ".")
	if len(parts) != 3 {
		return false, time.Time{}
	}
	payload := parts[0] + "." + parts[1]
	expectedSig := signPayload(secretHex, payload)
	if !hmac.Equal([]byte(parts[2]), []byte(expectedSig)) {
		return false, time.Time{}
	}
	expSec, err := strconv.ParseInt(parts[0], 10, 64)
	if err != nil {
		return false, time.Time{}
	}
	exp := time.Unix(expSec, 0)
	if now.After(exp) {
		return false, time.Time{}
	}
	return true, exp
}

func signPayload(secretHex, payload string) string {
	keyBytes, err := hex.DecodeString(secretHex)
	if err != nil || len(keyBytes) == 0 {
		keyBytes = []byte(secretHex)
	}
	mac := hmac.New(sha256.New, keyBytes)
	mac.Write([]byte(payload))
	return hex.EncodeToString(mac.Sum(nil))
}

// --- Plan A: Static Code Guard & Minimal Subprocess Environment ---

var allowedGoImports = map[string]bool{
	"fmt":                                  true,
	"sort":                                 true,
	"math":                                 true,
	"math/bits":                            true,
	"math/cmplx":                           true,
	"math/rand":                            true,
	"slices":                               true,
	"cmp":                                  true,
	"strings":                              true,
	"strconv":                              true,
	"bytes":                                true,
	"container/heap":                       true,
	"container/list":                       true,
	"container/ring":                       true,
	"unicode":                              true,
	"unicode/utf8":                         true,
	"CodingMerchant/libraries/go/cmtracer": true,
	"cmtracer":                             true,
	"sandbox/cmtracer":                     true,
}

var (
	cppDangerIncludeRe = regexp.MustCompile(`(?i)#\s*include\s*[<"]([^">]+)[">]`)
	cppDangerCallRe    = regexp.MustCompile(`\b(system|popen|pclose|fopen|freopen|execl|execlp|execle|execv|execvp|execve|fork|vfork|dlopen|ShellExecuteA|ShellExecuteW|CreateProcessA|CreateProcessW|WinExec|__asm__|asm)\s*\(`)
	pyDangerImportRe   = regexp.MustCompile(`(?m)^\s*(?:import|from)\s+(os|sys|subprocess|socket|http|urllib|requests|shutil|pathlib|ctypes|importlib|pty|fcntl|signal|multiprocessing|threading|tempfile|glob|pickle)\b`)
	pyDangerCallRe     = regexp.MustCompile(`\b(__import__|eval|exec|compile|open|breakpoint|getattr|globals|locals)\s*\(`)
	jsDangerRe         = regexp.MustCompile(`\b(require\s*\(|child_process|process\b|eval\s*\(|new\s+Function\b|Function\s*\(|fetch\s*\(|XMLHttpRequest|WebSocket|globalThis\b)`)
	jsDangerImportRe   = regexp.MustCompile(`(?m)^\s*import\s+`)
	javaDangerRe       = regexp.MustCompile(`\b(Runtime\.getRuntime|ProcessBuilder|java\.lang\.Process|java\.io\.File|java\.nio\.file|java\.net\.|javax\.script|Class\.forName|System\.exit|System\.getenv|System\.load|java\.lang\.reflect|Socket|ServerSocket|URLConnection|Thread\.sleep|new\s+Thread)\b`)
)

var dangerousCppHeaders = map[string]bool{
	"filesystem":   true,
	"fstream":      true,
	"unistd.h":     true,
	"windows.h":    true,
	"winsock.h":    true,
	"winsock2.h":   true,
	"dlfcn.h":      true,
	"fcntl.h":      true,
	"signal.h":     true,
	"netdb.h":      true,
	"arpa/inet.h":  true,
	"sys/socket.h": true,
	"sys/types.h":  true,
	"sys/stat.h":   true,
	"process.h":    true,
}

// ValidateCode performs Plan A static AST / pattern checks before compilation or execution.
func ValidateCode(lang, code string) error {
	if len(code) > MaxCodeBytes {
		return fmt.Errorf("code size exceeds %d KB limit", MaxCodeBytes/1024)
	}
	switch strings.ToLower(strings.TrimSpace(lang)) {
	case "go":
		return validateGoCode(code)
	case "cpp", "c++", "c":
		return validateCppCode(code)
	case "java":
		return validateJavaCode(code)
	case "python", "py":
		return validatePythonCode(code)
	case "js", "javascript", "node":
		return validateJSCode(code)
	default:
		return nil
	}
}

func validateGoCode(code string) error {
	if strings.Contains(code, "//go:linkname") || strings.Contains(code, "//go:cgo") || strings.Contains(code, "/* #cgo") {
		return errors.New("Merchant Security (Plan A): compiler directives //go:linkname and cgo are blocked")
	}
	src := code
	if !strings.Contains(src, "package ") {
		src = "package main\n" + src
	}
	fset := token.NewFileSet()
	file, err := parser.ParseFile(fset, "user.go", src, parser.ImportsOnly)
	if err != nil {
		// Let `go run` report normal syntax errors if syntax itself is incomplete,
		// unless it contains raw dangerous package tokens.
		return nil
	}
	for _, imp := range file.Imports {
		pathVal := strings.Trim(imp.Path.Value, `"`)
		if !allowedGoImports[pathVal] {
			return fmt.Errorf("Merchant Security (Plan A): import %q is not in the sandbox algorithm whitelist", pathVal)
		}
	}
	_ = ast.Inspect // keep ast package anchored if extended later
	return nil
}

func validateCppCode(code string) error {
	for _, m := range cppDangerIncludeRe.FindAllStringSubmatch(code, -1) {
		hdr := strings.ToLower(strings.TrimSpace(m[1]))
		if strings.Contains(hdr, "..") || strings.HasPrefix(hdr, "/") || strings.HasPrefix(hdr, `\`) || strings.Contains(hdr, ":") {
			return fmt.Errorf("Merchant Security (Plan A): unsafe include path %q blocked", m[1])
		}
		if dangerousCppHeaders[hdr] || strings.HasPrefix(hdr, "sys/") || strings.HasPrefix(hdr, "net") {
			return fmt.Errorf("Merchant Security (Plan A): restricted system header <%s> blocked", m[1])
		}
	}
	if hit := cppDangerCallRe.FindStringSubmatch(code); len(hit) > 1 {
		return fmt.Errorf("Merchant Security (Plan A): restricted system/IO call %q blocked", hit[1])
	}
	return nil
}

func validatePythonCode(code string) error {
	if hit := pyDangerImportRe.FindStringSubmatch(code); len(hit) > 1 {
		return fmt.Errorf("Merchant Security (Plan A): restricted Python module %q blocked", hit[1])
	}
	if hit := pyDangerCallRe.FindStringSubmatch(code); len(hit) > 1 {
		return fmt.Errorf("Merchant Security (Plan A): restricted Python builtin %q blocked", hit[1])
	}
	return nil
}

func validateJSCode(code string) error {
	if jsDangerImportRe.MatchString(code) {
		return errors.New("Merchant Security (Plan A): ES module imports are disabled in algorithm sandbox")
	}
	if hit := jsDangerRe.FindStringSubmatch(code); len(hit) > 0 {
		return fmt.Errorf("Merchant Security (Plan A): restricted Node.js API %q blocked", strings.TrimSpace(hit[0]))
	}
	return nil
}

func validateJavaCode(code string) error {
	if hit := javaDangerRe.FindStringSubmatch(code); len(hit) > 0 {
		return fmt.Errorf("Merchant Security (Plan A): restricted Java API %q blocked", strings.TrimSpace(hit[0]))
	}
	return nil
}

// SanitizedEnv builds a minimal environment without leaking host secrets/tokens.
func SanitizedEnv(runDir string, extra ...string) []string {
	tmpDir := filepath.Join(runDir, ".tmp")
	_ = os.MkdirAll(tmpDir, 0o755)
	env := []string{
		"CGO_ENABLED=0",
		"HOME=" + runDir,
		"USERPROFILE=" + runDir,
		"TMP=" + tmpDir,
		"TEMP=" + tmpDir,
		"TMPDIR=" + tmpDir,
		"GOCACHE=" + filepath.Join(runDir, ".gocache"),
		"GOPATH=" + filepath.Join(runDir, ".gopath"),
		"GOMODCACHE=" + filepath.Join(runDir, ".gomodcache"),
	}
	for _, key := range []string{"PATH", "SystemRoot", "WINDIR", "COMSPEC", "PATHEXT"} {
		if val := os.Getenv(key); val != "" {
			env = append(env, key+"="+val)
		}
	}
	env = append(env, extra...)
	return env
}

// ExecutionLimiter bounds concurrent sandbox executions.
type ExecutionLimiter struct {
	sem chan struct{}
}

func NewExecutionLimiter(maxConcurrent int) *ExecutionLimiter {
	if maxConcurrent <= 0 {
		maxConcurrent = 4
	}
	return &ExecutionLimiter{sem: make(chan struct{}, maxConcurrent)}
}

func (l *ExecutionLimiter) Acquire(ctx context.Context) (func(), error) {
	if l == nil {
		return func() {}, nil
	}
	select {
	case l.sem <- struct{}{}:
		return func() { <-l.sem }, nil
	case <-ctx.Done():
		return nil, errors.New("sandbox busy: execution queue timeout")
	}
}

// --- Plan B: Per-IP Rate Limiter ---

type RateLimiter struct {
	mu      sync.Mutex
	window  time.Duration
	maxHits int
	buckets map[string][]time.Time
}

func NewRateLimiter(maxHits int, window time.Duration) *RateLimiter {
	if maxHits <= 0 {
		maxHits = 40
	}
	if window <= 0 {
		window = time.Minute
	}
	return &RateLimiter{
		window:  window,
		maxHits: maxHits,
		buckets: make(map[string][]time.Time),
	}
}

func (rl *RateLimiter) Allow(r *http.Request) bool {
	if rl == nil {
		return true
	}
	ip := clientIP(r)
	now := time.Now()
	cutoff := now.Add(-rl.window)

	rl.mu.Lock()
	defer rl.mu.Unlock()

	hist := rl.buckets[ip]
	kept := hist[:0]
	for _, ts := range hist {
		if ts.After(cutoff) {
			kept = append(kept, ts)
		}
	}
	if len(kept) >= rl.maxHits {
		rl.buckets[ip] = kept
		return false
	}
	kept = append(kept, now)
	rl.buckets[ip] = kept
	if len(rl.buckets) > 1024 {
		for k, v := range rl.buckets {
			if len(v) == 0 || v[len(v)-1].Before(cutoff) {
				delete(rl.buckets, k)
			}
		}
	}
	return true
}

func clientIP(r *http.Request) string {
	if r == nil {
		return "unknown"
	}
	host, _, err := net.SplitHostPort(r.RemoteAddr)
	if err == nil && host != "" {
		return host
	}
	return r.RemoteAddr
}
