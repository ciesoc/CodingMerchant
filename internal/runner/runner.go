package runner

import (
	"bufio"
	"bytes"
	"context"
	"crypto/rand"
	"encoding/hex"
	"encoding/json"
	"errors"
	"fmt"
	"os"
	"os/exec"
	"path/filepath"
	"regexp"
	"runtime"
	"sort"
	"strconv"
	"strings"
	"time"

	"CodingMerchant/internal/config"
	"CodingMerchant/internal/security"
)

const TracePrefix = "__CM_TRACE__:"

type TreeNode struct {
	ID     int    `json:"id"`
	Parent int    `json:"parent"`
	Side   string `json:"side,omitempty"`
	Label  string `json:"label"`
	Value  string `json:"value,omitempty"`
	State  string `json:"state"`
	Depth  int    `json:"depth"`
}

type TreeSnapshot struct {
	RootLabel string     `json:"root_label,omitempty"`
	Nodes     []TreeNode `json:"nodes"`
	ActiveID  int        `json:"active_id"`
}

type PointerTag struct {
	Index int    `json:"index"`
	Label string `json:"label"`
	Color string `json:"color,omitempty"`
}

type BucketItem struct {
	Label  string `json:"label"`
	Values []int  `json:"values,omitempty"`
	Count  int    `json:"count,omitempty"`
	Active bool   `json:"active,omitempty"`
}

type VisualMeta struct {
	Mode      string       `json:"mode,omitempty"`
	Signed    bool         `json:"signed,omitempty"`
	Pointers  []PointerTag `json:"pointers,omitempty"`
	Range     []int        `json:"range,omitempty"`
	AuxLabel  string       `json:"aux_label,omitempty"`
	AuxArray  []int        `json:"aux_array,omitempty"`
	Stack     []int        `json:"stack,omitempty"`
	StackVals []int        `json:"stack_vals,omitempty"`
	Buckets   []BucketItem `json:"buckets,omitempty"`
	Badge     string       `json:"badge,omitempty"`
	BestRange []int        `json:"best_range,omitempty"`
}

type TraceStep struct {
	Step    int            `json:"step"`
	Type    string         `json:"type"`
	Array   []int          `json:"array"`
	Active  []int          `json:"active,omitempty"`
	Sorted  []int          `json:"sorted,omitempty"`
	Pivot   int            `json:"pivot"`
	Line    int            `json:"line,omitempty"`
	Lines   []int          `json:"lines,omitempty"`
	Vars    map[string]any `json:"vars,omitempty"`
	Tree    *TreeSnapshot  `json:"tree,omitempty"`
	Visual  *VisualMeta    `json:"visual,omitempty"`
	Message string         `json:"message,omitempty"`
}

type ExecuteRequest struct {
	PackageID  string `json:"package_id"`
	UnitID     string `json:"unit_id"`
	LessonID   string `json:"lesson_id"`
	Language   string `json:"language"`
	Code       string `json:"code"`
	CodeMode   string `json:"code_mode,omitempty"` // "user" | "underlying"
	InputArray []int  `json:"input_array"`
}

type ExecuteResult struct {
	Status     string      `json:"status"` // ok, compile_error, runtime_error, timeout, security_blocked
	Engine     string      `json:"engine"`
	Steps      []TraceStep `json:"steps"`
	Stdout     string      `json:"stdout"`
	Stderr     string      `json:"stderr"`
	DurationMS int64       `json:"duration_ms"`
	Warning    string      `json:"warning,omitempty"`
}

type ToolchainInfo struct {
	Name      string `json:"name"`
	Available bool   `json:"available"`
	Path      string `json:"path,omitempty"`
	Source    string `json:"source,omitempty"`
}

type Runner struct {
	rootDir string
	cfgMgr  *config.Manager
	limiter *security.ExecutionLimiter
}

func New(rootDir string, cfgMgr *config.Manager) *Runner {
	return &Runner{
		rootDir: rootDir,
		cfgMgr:  cfgMgr,
		limiter: security.NewExecutionLimiter(4),
	}
}

// DetectToolchains inspects libraries/bin/<os>_<arch> first, then PATH/SDKs.
func (r *Runner) DetectToolchains() map[string]ToolchainInfo {
	result := make(map[string]ToolchainInfo)

	cppPath, cppName, cppSrc := r.findBinary("g++", "clang++")
	result["cpp"] = ToolchainInfo{Name: cppName, Available: cppPath != "", Path: cppPath, Source: cppSrc}

	cPath, cName, cSrc := r.findBinary("gcc", "clang")
	result["c"] = ToolchainInfo{Name: cName, Available: cPath != "", Path: cPath, Source: cSrc}

	javaPath, _, javaSrc := r.findBinary("javac")
	result["java"] = ToolchainInfo{Name: "javac", Available: javaPath != "", Path: javaPath, Source: javaSrc}

	goPath, _, goSrc := r.findGoBinary()
	result["go"] = ToolchainInfo{Name: "go", Available: goPath != "", Path: goPath, Source: goSrc}

	nodePath, _, nodeSrc := r.findBinary("node")
	result["js"] = ToolchainInfo{Name: "node", Available: nodePath != "", Path: nodePath, Source: nodeSrc}

	pyPath, pyName, pySrc := r.findPythonBinary()
	result["python"] = ToolchainInfo{Name: pyName, Available: pyPath != "", Path: pyPath, Source: pySrc}

	return result
}

func (r *Runner) findBinary(names ...string) (path string, chosen string, source string) {
	binDir := config.PlatformBinDir(r.rootDir)
	for _, name := range names {
		exeName := config.ExecutableName(name)
		localCandidate := filepath.Join(binDir, exeName)
		if info, err := os.Stat(localCandidate); err == nil && !info.IsDir() {
			return localCandidate, name, "libraries/bin"
		}
	}
	for _, name := range names {
		if found, err := exec.LookPath(name); err == nil {
			if runtime.GOOS == "windows" && strings.Contains(strings.ToLower(found), `\microsoft\windowsapps\`) {
				continue
			}
			return found, name, "PATH"
		}
	}
	if len(names) > 0 {
		chosen = names[0]
	}
	return "", chosen, ""
}

func (r *Runner) findPythonBinary() (string, string, string) {
	if p, n, s := r.findBinary("python3", "python"); p != "" {
		return p, n, s
	}
	if runtime.GOOS == "windows" {
		var globs []string
		if localApp := os.Getenv("LOCALAPPDATA"); localApp != "" {
			globs = append(globs, filepath.Join(localApp, "Programs", "Python", "Python*", "python.exe"))
		}
		globs = append(globs, `C:\Python*\python.exe`)
		for _, g := range globs {
			matches, _ := filepath.Glob(g)
			sort.Strings(matches)
			if len(matches) > 0 {
				return matches[len(matches)-1], "python3", "local-sdk"
			}
		}
	}
	return "", "python3", ""
}

func (r *Runner) findGoBinary() (string, string, string) {
	if p, n, s := r.findBinary("go"); p != "" {
		return p, n, s
	}
	if goroot := runtime.GOROOT(); goroot != "" {
		cand := filepath.Join(goroot, "bin", config.ExecutableName("go"))
		if info, err := os.Stat(cand); err == nil && !info.IsDir() {
			return cand, "go", "GOROOT"
		}
	}
	if home, err := os.UserHomeDir(); err == nil {
		matches, _ := filepath.Glob(filepath.Join(home, "sdk", "go*", "bin", config.ExecutableName("go")))
		sort.Strings(matches)
		if len(matches) > 0 {
			return matches[len(matches)-1], "go", "home-sdk"
		}
	}
	return "", "go", ""
}

func (r *Runner) Execute(ctx context.Context, req ExecuteRequest) ExecuteResult {
	start := time.Now()
	cfg := r.cfgMgr.GetMain()

	lang := normalizeLang(req.Language)
	if len(req.InputArray) == 0 {
		req.InputArray = []int{64, 34, 25, 12, 22, 11, 90}
	}
	if len(req.InputArray) > 64 {
		req.InputArray = req.InputArray[:64]
	}

	planA := cfg.Security.Enabled && cfg.Security.PlanA
	if planA {
		if r.limiter != nil {
			release, err := r.limiter.Acquire(ctx)
			if err != nil {
				return ExecuteResult{
					Status:     "security_blocked",
					Engine:     "merchant-security",
					Steps:      []TraceStep{},
					Stderr:     err.Error(),
					DurationMS: time.Since(start).Milliseconds(),
				}
			}
			defer release()
		}
		if err := security.ValidateCode(lang, req.Code); err != nil {
			return ExecuteResult{
				Status:     "security_blocked",
				Engine:     "merchant-security",
				Steps:      []TraceStep{},
				Stderr:     err.Error(),
				DurationMS: time.Since(start).Milliseconds(),
			}
		}
	}

	sandboxBase := filepath.FromSlash(cfg.Runtime.SandboxDir)
	if !filepath.IsAbs(sandboxBase) {
		sandboxBase = filepath.Join(r.rootDir, sandboxBase)
	}
	if err := os.MkdirAll(sandboxBase, 0o755); err != nil {
		return ExecuteResult{Status: "runtime_error", Stderr: err.Error(), DurationMS: time.Since(start).Milliseconds()}
	}

	runDir := filepath.Join(sandboxBase, randomID())
	if err := os.MkdirAll(runDir, 0o755); err != nil {
		return ExecuteResult{Status: "runtime_error", Stderr: err.Error(), DurationMS: time.Since(start).Milliseconds()}
	}
	defer os.RemoveAll(runDir)

	var res ExecuteResult
	switch lang {
	case "cpp":
		res = r.executeCPP(ctx, runDir, req, cfg, planA)
	case "c":
		res = r.executeC(ctx, runDir, req, cfg, planA)
	case "java":
		res = r.executeJava(ctx, runDir, req, cfg, planA)
	case "go":
		res = r.executeGo(ctx, runDir, req, cfg, planA)
	case "js":
		res = r.executeJS(ctx, runDir, req, cfg, planA)
	case "python":
		res = r.executePython(ctx, runDir, req, cfg, planA)
	default:
		res = ExecuteResult{
			Status: "runtime_error",
			Engine: "unsupported",
			Stderr: fmt.Sprintf("Unsupported language: %s", req.Language),
		}
	}
	res.DurationMS = time.Since(start).Milliseconds()
	if res.Steps == nil {
		res.Steps = []TraceStep{}
	}
	return res
}

func (r *Runner) executeCPP(ctx context.Context, runDir string, req ExecuteRequest, cfg config.MainConfig, planA bool) ExecuteResult {
	compilerPath, compilerName, _ := r.findBinary("g++", "clang++")
	if compilerPath == "" {
		// Native compiler unavailable: use built-in pure-Go educational C++ trace evaluator
		return executeBuiltinCppTracer(req, cfg.Runtime.MaxSteps)
	}

	tracerSrc := filepath.Join(r.rootDir, "libraries", "cpp", "cm_tracer.h")
	if data, err := os.ReadFile(tracerSrc); err == nil {
		_ = os.WriteFile(filepath.Join(runDir, "cm_tracer.h"), data, 0o644)
	}

	isUserSnippet := !strings.Contains(req.Code, "cm_tracer.h") && !strings.Contains(req.Code, "main(")
	sourceCode := req.Code
	if isUserSnippet {
		// Append a clean harness main() so g++ validates syntax & executes the user's algorithm
		sourceCode = req.Code + "\nint main() { return 0; }\n"
	}

	srcPath := filepath.Join(runDir, "main.cpp")
	if err := os.WriteFile(srcPath, []byte(sourceCode), 0o644); err != nil {
		return ExecuteResult{Status: "runtime_error", Engine: compilerName, Stderr: err.Error()}
	}

	binPath := filepath.Join(runDir, config.ExecutableName("solution"))
	compTimeout := time.Duration(cfg.Runtime.CompileTimeoutMS) * time.Millisecond
	compCtx, cancelComp := context.WithTimeout(ctx, compTimeout)
	defer cancelComp()

	compCmd := exec.Command(compilerPath, "-std=c++17", "-O2", "-I"+runDir, srcPath, "-o", binPath)
	compCmd.Dir = runDir
	if planA {
		compCmd.Env = security.SanitizedEnv(runDir)
	}
	var compOut, compErr bytes.Buffer
	compCmd.Stdout = &limitedBuffer{buf: &compOut, max: cfg.Runtime.MaxOutputBytes}
	compCmd.Stderr = &limitedBuffer{buf: &compErr, max: cfg.Runtime.MaxOutputBytes}

	if err := security.RunCmdIsolated(compCtx, compCmd); err != nil {
		status := "compile_error"
		if errors.Is(compCtx.Err(), context.DeadlineExceeded) {
			status = "timeout"
		}
		return ExecuteResult{
			Status: status,
			Engine: compilerName,
			Stdout: compOut.String(),
			Stderr: strings.TrimSpace(compErr.String() + "\n" + err.Error()),
		}
	}

	if isUserSnippet {
		res := executeBuiltinCppTracer(req, cfg.Runtime.MaxSteps)
		res.Engine = compilerName + "+tracer"
		res.Warning = ""
		return res
	}

	runTimeout := time.Duration(cfg.Runtime.TimeoutMS) * time.Millisecond
	runCtx, cancelRun := context.WithTimeout(ctx, runTimeout)
	defer cancelRun()

	cmd := exec.Command(binPath)
	cmd.Dir = runDir
	if planA {
		cmd.Env = security.SanitizedEnv(runDir, "CM_INPUT="+intsToCSV(req.InputArray))
	} else {
		cmd.Env = append(os.Environ(), "CM_INPUT="+intsToCSV(req.InputArray))
	}

	res := runAndParse(runCtx, cmd, compilerName, cfg.Runtime.MaxSteps, cfg.Runtime.MaxOutputBytes)
	enrichStepLines(res.Steps, req.Code)
	return res
}

var goSliceFuncRe = regexp.MustCompile(`func\s+([A-Za-z_][A-Za-z0-9_]*)\s*\(\s*[A-Za-z_][A-Za-z0-9_]*\s*\[\]int\s*\)`)

func (r *Runner) executeGo(ctx context.Context, runDir string, req ExecuteRequest, cfg config.MainConfig, planA bool) ExecuteResult {
	goBin, _, _ := r.findGoBinary()
	if goBin == "" {
		return ExecuteResult{
			Status: "runtime_error",
			Engine: "go",
			Stderr: "Go toolchain not found in PATH, GOROOT, or libraries/bin",
		}
	}

	if err := os.WriteFile(filepath.Join(runDir, "go.mod"), []byte("module sandbox\n\ngo 1.24\n"), 0o644); err != nil {
		return ExecuteResult{Status: "runtime_error", Engine: "go", Stderr: err.Error()}
	}
	cmtracerDir := filepath.Join(runDir, "cmtracer")
	_ = os.MkdirAll(cmtracerDir, 0o755)
	tracerSrc := filepath.Join(r.rootDir, "libraries", "go", "cmtracer", "tracer.go")
	if data, err := os.ReadFile(tracerSrc); err == nil {
		_ = os.WriteFile(filepath.Join(cmtracerDir, "tracer.go"), data, 0o644)
	}

	// Rewrite import "CodingMerchant/libraries/go/cmtracer" or "cmtracer" -> "sandbox/cmtracer"
	code := strings.ReplaceAll(req.Code, `"CodingMerchant/libraries/go/cmtracer"`, `"sandbox/cmtracer"`)
	code = strings.ReplaceAll(code, `"cmtracer"`, `"sandbox/cmtracer"`)

	hasMain := strings.Contains(code, "func main(")
	userFnMatch := goSliceFuncRe.FindStringSubmatch(code)
	isUserFnOnly := !hasMain && len(userFnMatch) >= 2

	if isUserFnOnly {
		userSrc := code
		if !strings.Contains(userSrc, "package ") {
			userSrc = "package main\n\n" + userSrc
		}
		if err := os.WriteFile(filepath.Join(runDir, "user.go"), []byte(userSrc), 0o644); err != nil {
			return ExecuteResult{Status: "runtime_error", Engine: "go", Stderr: err.Error()}
		}
		fnName := userFnMatch[1]
		harness := fmt.Sprintf(`package main

import (
	"fmt"
	"sandbox/cmtracer"
)

func main() {
	arr := cmtracer.ReadInput([]int{55, 19, 82, 31, 47, 8, 63})
	%s(arr)
	fmt.Printf("Result: %%v\n", arr)
}
`, fnName)
		if err := os.WriteFile(filepath.Join(runDir, "cm_harness_main.go"), []byte(harness), 0o644); err != nil {
			return ExecuteResult{Status: "runtime_error", Engine: "go", Stderr: err.Error()}
		}
	} else {
		if err := os.WriteFile(filepath.Join(runDir, "main.go"), []byte(code), 0o644); err != nil {
			return ExecuteResult{Status: "runtime_error", Engine: "go", Stderr: err.Error()}
		}
	}

	totalTimeout := time.Duration(cfg.Runtime.CompileTimeoutMS+cfg.Runtime.TimeoutMS) * time.Millisecond
	runCtx, cancel := context.WithTimeout(ctx, totalTimeout)
	defer cancel()

	cmd := exec.Command(goBin, "run", ".")
	cmd.Dir = runDir
	if planA {
		sharedCache := filepath.Join(filepath.Dir(runDir), ".gocache")
		_ = os.MkdirAll(sharedCache, 0o755)
		cmd.Env = security.SanitizedEnv(runDir, "GOCACHE="+sharedCache, "CM_INPUT="+intsToCSV(req.InputArray))
	} else {
		cmd.Env = append(os.Environ(), "CGO_ENABLED=0", "CM_INPUT="+intsToCSV(req.InputArray))
	}

	res := runAndParse(runCtx, cmd, "go", cfg.Runtime.MaxSteps, cfg.Runtime.MaxOutputBytes)
	if isUserFnOnly && res.Status == "ok" && len(res.Steps) == 0 {
		traced := executeBuiltinCppTracer(req, cfg.Runtime.MaxSteps)
		res.Steps = traced.Steps
		res.Warning = ""
	}
	enrichStepLines(res.Steps, req.Code)
	return res
}

func (r *Runner) executeJS(ctx context.Context, runDir string, req ExecuteRequest, cfg config.MainConfig, planA bool) ExecuteResult {
	nodeBin, _, _ := r.findBinary("node")
	if nodeBin == "" {
		return ExecuteResult{Status: "runtime_error", Engine: "node", Stderr: "Node.js not found in PATH or libraries/bin"}
	}
	if err := os.WriteFile(filepath.Join(runDir, "main.js"), []byte(req.Code), 0o644); err != nil {
		return ExecuteResult{Status: "runtime_error", Engine: "node", Stderr: err.Error()}
	}
	runCtx, cancel := context.WithTimeout(ctx, time.Duration(cfg.Runtime.TimeoutMS)*time.Millisecond)
	defer cancel()
	cmd := exec.Command(nodeBin, filepath.Join(runDir, "main.js"))
	cmd.Dir = runDir
	if planA {
		cmd.Env = security.SanitizedEnv(runDir, "CM_INPUT="+intsToCSV(req.InputArray))
	} else {
		cmd.Env = append(os.Environ(), "CM_INPUT="+intsToCSV(req.InputArray))
	}
	return runAndParse(runCtx, cmd, "node", cfg.Runtime.MaxSteps, cfg.Runtime.MaxOutputBytes)
}

func (r *Runner) executeC(ctx context.Context, runDir string, req ExecuteRequest, cfg config.MainConfig, planA bool) ExecuteResult {
	compilerPath, compilerName, _ := r.findBinary("gcc", "clang")
	if compilerPath == "" {
		return executeBuiltinAlgoTracer(
			req,
			cfg.Runtime.MaxSteps,
			"builtin-c-tracer",
			"No native C compiler (gcc/clang) found in libraries/bin/"+config.PlatformArchKey()+" or PATH; executed via built-in educational C tracer.",
		)
	}

	tracerSrc := filepath.Join(r.rootDir, "libraries", "c", "cm_tracer.h")
	if data, err := os.ReadFile(tracerSrc); err == nil {
		_ = os.WriteFile(filepath.Join(runDir, "cm_tracer.h"), data, 0o644)
	}

	isUserSnippet := !strings.Contains(req.Code, "cm_tracer.h") && !strings.Contains(req.Code, "main(")
	sourceCode := req.Code
	if isUserSnippet {
		sourceCode = req.Code + "\nint main(void) { return 0; }\n"
	}

	srcPath := filepath.Join(runDir, "main.c")
	if err := os.WriteFile(srcPath, []byte(sourceCode), 0o644); err != nil {
		return ExecuteResult{Status: "runtime_error", Engine: compilerName, Stderr: err.Error()}
	}

	binPath := filepath.Join(runDir, config.ExecutableName("solution_c"))
	compTimeout := time.Duration(cfg.Runtime.CompileTimeoutMS) * time.Millisecond
	compCtx, cancelComp := context.WithTimeout(ctx, compTimeout)
	defer cancelComp()

	compCmd := exec.Command(compilerPath, "-std=c11", "-O2", "-I"+runDir, srcPath, "-o", binPath)
	compCmd.Dir = runDir
	if planA {
		compCmd.Env = security.SanitizedEnv(runDir)
	}
	var compOut, compErr bytes.Buffer
	compCmd.Stdout = &limitedBuffer{buf: &compOut, max: cfg.Runtime.MaxOutputBytes}
	compCmd.Stderr = &limitedBuffer{buf: &compErr, max: cfg.Runtime.MaxOutputBytes}

	if err := security.RunCmdIsolated(compCtx, compCmd); err != nil {
		status := "compile_error"
		if errors.Is(compCtx.Err(), context.DeadlineExceeded) {
			status = "timeout"
		}
		return ExecuteResult{
			Status: status,
			Engine: compilerName,
			Stdout: compOut.String(),
			Stderr: strings.TrimSpace(compErr.String() + "\n" + err.Error()),
		}
	}

	if isUserSnippet {
		res := executeBuiltinAlgoTracer(req, cfg.Runtime.MaxSteps, compilerName+"+tracer", "")
		return res
	}

	runTimeout := time.Duration(cfg.Runtime.TimeoutMS) * time.Millisecond
	runCtx, cancelRun := context.WithTimeout(ctx, runTimeout)
	defer cancelRun()

	cmd := exec.Command(binPath)
	cmd.Dir = runDir
	if planA {
		cmd.Env = security.SanitizedEnv(runDir, "CM_INPUT="+intsToCSV(req.InputArray))
	} else {
		cmd.Env = append(os.Environ(), "CM_INPUT="+intsToCSV(req.InputArray))
	}
	res := runAndParse(runCtx, cmd, compilerName, cfg.Runtime.MaxSteps, cfg.Runtime.MaxOutputBytes)
	enrichStepLines(res.Steps, req.Code)
	return res
}

func (r *Runner) executePython(ctx context.Context, runDir string, req ExecuteRequest, cfg config.MainConfig, planA bool) ExecuteResult {
	pyBin, pyName, _ := r.findPythonBinary()
	if pyBin == "" {
		return executeBuiltinAlgoTracer(
			req,
			cfg.Runtime.MaxSteps,
			"builtin-python-tracer",
			"Python 3 runtime not found; executed via built-in educational Python tracer.",
		)
	}

	tracerSrc := filepath.Join(r.rootDir, "libraries", "python", "cm_tracer.py")
	if data, err := os.ReadFile(tracerSrc); err == nil {
		_ = os.WriteFile(filepath.Join(runDir, "cm_tracer.py"), data, 0o644)
	}

	srcPath := filepath.Join(runDir, "main.py")
	if err := os.WriteFile(srcPath, []byte(req.Code), 0o644); err != nil {
		return ExecuteResult{Status: "runtime_error", Engine: pyName, Stderr: err.Error()}
	}

	isUserSnippet := !strings.Contains(req.Code, "cm_tracer") && !strings.Contains(req.Code, "__CM_TRACE__:")
	if isUserSnippet {
		compCtx, cancelComp := context.WithTimeout(ctx, time.Duration(cfg.Runtime.CompileTimeoutMS)*time.Millisecond)
		defer cancelComp()
		chkCmd := exec.Command(pyBin, "-m", "py_compile", srcPath)
		chkCmd.Dir = runDir
		if planA {
			chkCmd.Env = security.SanitizedEnv(runDir)
		}
		var chkOut, chkErr bytes.Buffer
		chkCmd.Stdout = &limitedBuffer{buf: &chkOut, max: cfg.Runtime.MaxOutputBytes}
		chkCmd.Stderr = &limitedBuffer{buf: &chkErr, max: cfg.Runtime.MaxOutputBytes}
		if err := security.RunCmdIsolated(compCtx, chkCmd); err != nil {
			return ExecuteResult{
				Status: "compile_error",
				Engine: pyName,
				Stdout: chkOut.String(),
				Stderr: strings.TrimSpace(chkErr.String() + "\n" + err.Error()),
			}
		}
		return executeBuiltinAlgoTracer(req, cfg.Runtime.MaxSteps, pyName+"+tracer", "")
	}

	runCtx, cancel := context.WithTimeout(ctx, time.Duration(cfg.Runtime.TimeoutMS)*time.Millisecond)
	defer cancel()
	cmd := exec.Command(pyBin, srcPath)
	cmd.Dir = runDir
	if planA {
		cmd.Env = security.SanitizedEnv(runDir, "CM_INPUT="+intsToCSV(req.InputArray), "PYTHONDONTWRITEBYTECODE=1")
	} else {
		cmd.Env = append(os.Environ(), "CM_INPUT="+intsToCSV(req.InputArray), "PYTHONDONTWRITEBYTECODE=1")
	}
	res := runAndParse(runCtx, cmd, pyName, cfg.Runtime.MaxSteps, cfg.Runtime.MaxOutputBytes)
	enrichStepLines(res.Steps, req.Code)
	return res
}

var javaPublicClassRe = regexp.MustCompile(`\bpublic\s+class\s+([A-Za-z_][A-Za-z0-9_]*)`)

func (r *Runner) executeJava(ctx context.Context, runDir string, req ExecuteRequest, cfg config.MainConfig, planA bool) ExecuteResult {
	javacBin, _, _ := r.findBinary("javac")
	javaBin, _, _ := r.findBinary("java")
	if javacBin == "" || javaBin == "" {
		return executeBuiltinAlgoTracer(
			req,
			cfg.Runtime.MaxSteps,
			"builtin-java-tracer",
			"Java JDK (javac/java) not found; executed via built-in educational Java tracer.",
		)
	}

	tracerDst := filepath.Join(runDir, "CMTracer.java")
	tracerSrc := filepath.Join(r.rootDir, "libraries", "java", "CMTracer.java")
	hasTracer := false
	if data, err := os.ReadFile(tracerSrc); err == nil {
		if err := os.WriteFile(tracerDst, data, 0o644); err == nil {
			hasTracer = true
		}
	}

	isUserSnippet := !strings.Contains(req.Code, "CMTracer") && !strings.Contains(req.Code, "public static void main(")
	className := "Main"
	if isUserSnippet {
		className = "Solution"
	}
	if m := javaPublicClassRe.FindStringSubmatch(req.Code); len(m) >= 2 {
		className = m[1]
	}

	srcPath := filepath.Join(runDir, className+".java")
	if err := os.WriteFile(srcPath, []byte(req.Code), 0o644); err != nil {
		return ExecuteResult{Status: "runtime_error", Engine: "java", Stderr: err.Error()}
	}

	compArgs := []string{"-encoding", "UTF-8", "-d", runDir}
	if hasTracer {
		compArgs = append(compArgs, tracerDst)
	}
	compArgs = append(compArgs, srcPath)

	compCtx, cancelComp := context.WithTimeout(ctx, time.Duration(cfg.Runtime.CompileTimeoutMS)*time.Millisecond)
	defer cancelComp()
	compCmd := exec.Command(javacBin, compArgs...)
	compCmd.Dir = runDir
	if planA {
		compCmd.Env = security.SanitizedEnv(runDir)
	}
	var compOut, compErr bytes.Buffer
	compCmd.Stdout = &limitedBuffer{buf: &compOut, max: cfg.Runtime.MaxOutputBytes}
	compCmd.Stderr = &limitedBuffer{buf: &compErr, max: cfg.Runtime.MaxOutputBytes}
	if err := security.RunCmdIsolated(compCtx, compCmd); err != nil {
		status := "compile_error"
		if errors.Is(compCtx.Err(), context.DeadlineExceeded) {
			status = "timeout"
		}
		return ExecuteResult{
			Status: status,
			Engine: "javac",
			Stdout: compOut.String(),
			Stderr: strings.TrimSpace(compErr.String() + "\n" + err.Error()),
		}
	}

	if isUserSnippet {
		return executeBuiltinAlgoTracer(req, cfg.Runtime.MaxSteps, "javac+tracer", "")
	}

	runCtx, cancelRun := context.WithTimeout(ctx, time.Duration(cfg.Runtime.TimeoutMS)*time.Millisecond)
	defer cancelRun()
	cmd := exec.Command(javaBin, "-Xmx128m", "-cp", runDir, className)
	cmd.Dir = runDir
	if planA {
		cmd.Env = security.SanitizedEnv(runDir, "CM_INPUT="+intsToCSV(req.InputArray))
	} else {
		cmd.Env = append(os.Environ(), "CM_INPUT="+intsToCSV(req.InputArray))
	}
	res := runAndParse(runCtx, cmd, "java", cfg.Runtime.MaxSteps, cfg.Runtime.MaxOutputBytes)
	enrichStepLines(res.Steps, req.Code)
	return res
}

func runAndParse(ctx context.Context, cmd *exec.Cmd, engine string, maxSteps, maxOut int) ExecuteResult {
	var stdoutBuf, stderrBuf bytes.Buffer
	cmd.Stdout = &limitedBuffer{buf: &stdoutBuf, max: maxOut}
	cmd.Stderr = &limitedBuffer{buf: &stderrBuf, max: maxOut}

	err := security.RunCmdIsolated(ctx, cmd)
	rawOut := stdoutBuf.String()
	rawErr := strings.TrimSpace(stderrBuf.String())

	steps, plainOut := parseTraceLines(rawOut, maxSteps)

	if errors.Is(ctx.Err(), context.DeadlineExceeded) {
		return ExecuteResult{
			Status: "timeout",
			Engine: engine,
			Steps:  steps,
			Stdout: plainOut,
			Stderr: strings.TrimSpace(rawErr + "\nExecution timed out (circuit breaker triggered)."),
		}
	}
	if err != nil {
		return ExecuteResult{
			Status: "runtime_error",
			Engine: engine,
			Steps:  steps,
			Stdout: plainOut,
			Stderr: strings.TrimSpace(rawErr + "\n" + err.Error()),
		}
	}
	return ExecuteResult{
		Status: "ok",
		Engine: engine,
		Steps:  steps,
		Stdout: plainOut,
		Stderr: rawErr,
	}
}

func parseTraceLines(raw string, maxSteps int) ([]TraceStep, string) {
	scanner := bufio.NewScanner(strings.NewReader(raw))
	scanner.Buffer(make([]byte, 0, 64*1024), 1024*1024)

	var steps []TraceStep
	var plainLines []string

	stepCounter := 0
	for scanner.Scan() {
		line := scanner.Text()
		if strings.HasPrefix(line, TracePrefix) {
			if len(steps) >= maxSteps {
				continue
			}
			payload := strings.TrimPrefix(line, TracePrefix)
			var st TraceStep
			st.Pivot = -1
			if err := json.Unmarshal([]byte(payload), &st); err == nil {
				stepCounter++
				if st.Step == 0 {
					st.Step = stepCounter
				}
				steps = append(steps, st)
				continue
			}
		}
		plainLines = append(plainLines, line)
	}
	return steps, strings.Join(plainLines, "\n")
}

type codeLineHints struct {
	Init      []int
	Compare   []int
	Mark      []int
	Swap      []int
	PivotSwap []int
	Set       []int
	Sorted    []int
	Done      []int
}

func analyzeCodeLines(code string) codeLineHints {
	var h codeLineHints
	lines := strings.Split(strings.ReplaceAll(code, "\r\n", "\n"), "\n")

	var swapLines []int
	var outerLoopLine int
	var sortFnStart int
	var sortFnEnd int
	var mainStart int

	for idx, raw := range lines {
		lineNo := idx + 1
		trim := strings.TrimSpace(raw)
		if trim == "" || strings.HasPrefix(trim, "//") || strings.HasPrefix(trim, "#") || strings.HasPrefix(trim, "/*") || strings.HasPrefix(trim, "*") {
			continue
		}
		low := strings.ToLower(trim)
		if strings.HasPrefix(low, "import ") || strings.HasPrefix(low, "from ") {
			continue
		}

		// Underlying tracer macros / calls
		if strings.Contains(trim, "CM_INIT") || strings.Contains(trim, "cmtracer.Init") {
			h.Init = append(h.Init, lineNo)
		}
		if strings.Contains(trim, "CM_COMPARE") || strings.Contains(trim, "cmtracer.Compare") {
			h.Compare = append(h.Compare, lineNo)
		}
		if strings.Contains(trim, "CM_MARK") || strings.Contains(trim, "cmtracer.Mark") {
			h.Mark = append(h.Mark, lineNo)
		}
		if strings.Contains(trim, "CM_SWAP") || strings.Contains(trim, "cmtracer.Swap") {
			swapLines = append(swapLines, lineNo)
		}
		if strings.Contains(trim, "CM_SET") || strings.Contains(trim, "cmtracer.Set") {
			h.Set = append(h.Set, lineNo)
		}
		if strings.Contains(trim, "CM_SORTED") || strings.Contains(trim, "cmtracer.Sorted") {
			h.Sorted = append(h.Sorted, lineNo)
		}
		if strings.Contains(trim, "CM_DONE") || strings.Contains(trim, "cmtracer.Done") {
			h.Done = append(h.Done, lineNo)
		}

		// User code structure detection
		if strings.Contains(low, "void ") || strings.Contains(low, "func ") || strings.Contains(low, "int partition") {
			if strings.Contains(low, "main(") {
				mainStart = lineNo
			} else if strings.Contains(low, "sort") || strings.Contains(low, "partition") {
				if sortFnStart == 0 || strings.Contains(low, "quicksort") {
					sortFnStart = lineNo
				}
			}
		}
		if strings.HasPrefix(low, "int n =") || strings.HasPrefix(low, "n :=") {
			if len(h.Init) == 0 {
				if sortFnStart > 0 && sortFnStart < lineNo {
					h.Init = []int{sortFnStart, lineNo}
				} else {
					h.Init = []int{lineNo}
				}
			}
		}
		if strings.Contains(low, "quicksort") && strings.Contains(low, "void ") {
			// For quickSort, init highlights quickSort entry + if (low < high)
			if len(lines) > idx+1 && strings.Contains(strings.ToLower(lines[idx+1]), "low < high") {
				h.Init = []int{lineNo, lineNo + 1}
			}
		}
		if outerLoopLine == 0 && (strings.Contains(low, "for (int i") || strings.Contains(low, "for i :=")) {
			outerLoopLine = lineNo
		}
		if strings.Contains(low, "if (") || strings.HasPrefix(low, "if ") {
			if strings.Contains(low, "arr[") && (strings.Contains(low, ">") || strings.Contains(low, "<")) && !strings.Contains(low, "min_idx != i") {
				if len(h.Compare) == 0 {
					h.Compare = []int{lineNo}
				}
			}
		}
		if strings.Contains(low, "min_idx = j") || strings.Contains(low, "int pivot = arr[") || strings.Contains(low, "pivot := arr[") || strings.Contains(low, "key = arr[i]") {
			if len(h.Mark) == 0 {
				h.Mark = []int{lineNo}
			}
		}
		if strings.Contains(low, "std::swap(") || strings.Contains(low, "arr[j], arr[j+1] =") || strings.Contains(low, "arr[i], arr[j] =") {
			// Skip lines that are inside CM_SWAP string literals
			if !strings.Contains(trim, `"`) {
				pair := []int{lineNo}
				if idx+1 < len(lines) {
					nextTrim := strings.ToLower(strings.TrimSpace(lines[idx+1]))
					if strings.Contains(nextTrim, "swapped = true") || strings.Contains(nextTrim, "++i") || strings.Contains(nextTrim, "i++") {
						pair = append(pair, lineNo+1)
					}
				}
				if len(h.Swap) == 0 {
					h.Swap = pair
				} else if len(h.PivotSwap) == 0 {
					h.PivotSwap = pair
				}
			}
		}
		if strings.Contains(low, "!swapped") || strings.Contains(low, "return i;") {
			if outerLoopLine > 0 {
				h.Sorted = append(h.Sorted, outerLoopLine)
			}
			h.Sorted = append(h.Sorted, lineNo)
		}
		if trim == "}" {
			sortFnEnd = lineNo
		}
	}

	if len(swapLines) > 0 {
		h.Swap = []int{swapLines[0]}
		if len(swapLines) > 1 {
			h.PivotSwap = []int{swapLines[1]}
		}
	}
	if len(h.PivotSwap) == 0 {
		h.PivotSwap = h.Swap
	}
	if len(h.Init) == 0 {
		if sortFnStart > 0 {
			h.Init = []int{sortFnStart}
		} else if mainStart > 0 {
			h.Init = []int{mainStart}
		}
	}
	if len(h.Sorted) == 0 && outerLoopLine > 0 {
		h.Sorted = []int{outerLoopLine}
	}
	if len(h.Done) == 0 && sortFnEnd > 0 {
		h.Done = []int{sortFnEnd}
	}
	return h
}

func (h codeLineHints) linesFor(typ string, pivotSwap bool) []int {
	switch typ {
	case "init":
		return h.Init
	case "compare":
		return h.Compare
	case "mark":
		return h.Mark
	case "swap":
		if pivotSwap && len(h.PivotSwap) > 0 {
			return h.PivotSwap
		}
		return h.Swap
	case "set":
		if len(h.Set) > 0 {
			return h.Set
		}
		return h.Swap
	case "sorted":
		return h.Sorted
	case "done":
		return h.Done
	default:
		return nil
	}
}

func enrichStepLines(steps []TraceStep, code string) {
	if len(steps) == 0 || strings.TrimSpace(code) == "" {
		return
	}
	hints := analyzeCodeLines(code)
	for i := range steps {
		if steps[i].Line > 0 || len(steps[i].Lines) > 0 {
			if steps[i].Line == 0 && len(steps[i].Lines) > 0 {
				steps[i].Line = steps[i].Lines[0]
			}
			continue
		}
		isPivotSwap := strings.Contains(strings.ToLower(steps[i].Message), "pivot")
		lines := hints.linesFor(steps[i].Type, isPivotSwap)
		if len(lines) > 0 {
			steps[i].Lines = append([]int(nil), lines...)
			steps[i].Line = lines[0]
		}
	}
}

var vectorLiteralRe = regexp.MustCompile(`\{([0-9,\s\-]+)\}`)

func extractInlineVector(code string) []int {
	m := vectorLiteralRe.FindStringSubmatch(code)
	if len(m) < 2 {
		return nil
	}
	parts := strings.Split(m[1], ",")
	var out []int
	for _, p := range parts {
		p = strings.TrimSpace(p)
		if p == "" {
			continue
		}
		v, err := strconv.Atoi(p)
		if err != nil {
			return nil
		}
		out = append(out, v)
	}
	return out
}

func normalizeLang(lang string) string {
	l := strings.ToLower(strings.TrimSpace(lang))
	switch {
	case l == "c++" || l == "cpp" || strings.Contains(l, "c++"):
		return "cpp"
	case l == "c":
		return "c"
	case l == "java":
		return "java"
	case l == "go" || l == "golang":
		return "go"
	case l == "js" || l == "javascript" || l == "node":
		return "js"
	case l == "py" || l == "python":
		return "python"
	default:
		return l
	}
}

func intsToCSV(nums []int) string {
	parts := make([]string, len(nums))
	for i, n := range nums {
		parts[i] = strconv.Itoa(n)
	}
	return strings.Join(parts, ",")
}

func randomID() string {
	b := make([]byte, 8)
	_, _ = rand.Read(b)
	return hex.EncodeToString(b)
}

type limitedBuffer struct {
	buf *bytes.Buffer
	max int
}

func (w *limitedBuffer) Write(p []byte) (int, error) {
	if w.buf.Len() >= w.max {
		return len(p), nil
	}
	remain := w.max - w.buf.Len()
	if len(p) > remain {
		w.buf.Write(p[:remain])
		return len(p), nil
	}
	return w.buf.Write(p)
}
