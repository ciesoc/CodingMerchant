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
)

const TracePrefix = "__CM_TRACE__:"

type TraceStep struct {
	Step    int            `json:"step"`
	Type    string         `json:"type"`
	Array   []int          `json:"array"`
	Active  []int          `json:"active,omitempty"`
	Sorted  []int          `json:"sorted,omitempty"`
	Pivot   int            `json:"pivot"`
	Vars    map[string]any `json:"vars,omitempty"`
	Message string         `json:"message,omitempty"`
}

type ExecuteRequest struct {
	PackageID  string `json:"package_id"`
	UnitID     string `json:"unit_id"`
	LessonID   string `json:"lesson_id"`
	Language   string `json:"language"`
	Code       string `json:"code"`
	InputArray []int  `json:"input_array"`
}

type ExecuteResult struct {
	Status     string      `json:"status"` // ok, compile_error, runtime_error, timeout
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
}

func New(rootDir string, cfgMgr *config.Manager) *Runner {
	return &Runner{rootDir: rootDir, cfgMgr: cfgMgr}
}

// DetectToolchains inspects libraries/bin/<os>_<arch> first, then PATH/SDKs.
func (r *Runner) DetectToolchains() map[string]ToolchainInfo {
	result := make(map[string]ToolchainInfo)

	cppPath, cppName, cppSrc := r.findBinary("g++", "clang++")
	result["cpp"] = ToolchainInfo{Name: cppName, Available: cppPath != "", Path: cppPath, Source: cppSrc}

	goPath, _, goSrc := r.findGoBinary()
	result["go"] = ToolchainInfo{Name: "go", Available: goPath != "", Path: goPath, Source: goSrc}

	nodePath, _, nodeSrc := r.findBinary("node")
	result["js"] = ToolchainInfo{Name: "node", Available: nodePath != "", Path: nodePath, Source: nodeSrc}

	pyPath, pyName, pySrc := r.findBinary("python3", "python")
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
			return found, name, "PATH"
		}
	}
	if len(names) > 0 {
		chosen = names[0]
	}
	return "", chosen, ""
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
		res = r.executeCPP(ctx, runDir, req, cfg)
	case "go":
		res = r.executeGo(ctx, runDir, req, cfg)
	case "js":
		res = r.executeJS(ctx, runDir, req, cfg)
	case "python":
		res = r.executePython(ctx, runDir, req, cfg)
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

func (r *Runner) executeCPP(ctx context.Context, runDir string, req ExecuteRequest, cfg config.MainConfig) ExecuteResult {
	compilerPath, compilerName, _ := r.findBinary("g++", "clang++")
	if compilerPath == "" {
		// Native compiler unavailable: use built-in pure-Go educational C++ trace evaluator
		return executeBuiltinCppTracer(req, cfg.Runtime.MaxSteps)
	}

	tracerSrc := filepath.Join(r.rootDir, "libraries", "cpp", "cm_tracer.h")
	if data, err := os.ReadFile(tracerSrc); err == nil {
		_ = os.WriteFile(filepath.Join(runDir, "cm_tracer.h"), data, 0o644)
	}

	srcPath := filepath.Join(runDir, "main.cpp")
	if err := os.WriteFile(srcPath, []byte(req.Code), 0o644); err != nil {
		return ExecuteResult{Status: "runtime_error", Engine: compilerName, Stderr: err.Error()}
	}

	binPath := filepath.Join(runDir, config.ExecutableName("solution"))
	compTimeout := time.Duration(cfg.Runtime.CompileTimeoutMS) * time.Millisecond
	compCtx, cancelComp := context.WithTimeout(ctx, compTimeout)
	defer cancelComp()

	compCmd := exec.CommandContext(compCtx, compilerPath, "-std=c++17", "-O2", "-I"+runDir, srcPath, "-o", binPath)
	compCmd.Dir = runDir
	var compOut, compErr bytes.Buffer
	compCmd.Stdout = &limitedBuffer{buf: &compOut, max: cfg.Runtime.MaxOutputBytes}
	compCmd.Stderr = &limitedBuffer{buf: &compErr, max: cfg.Runtime.MaxOutputBytes}

	if err := compCmd.Run(); err != nil {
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

	runTimeout := time.Duration(cfg.Runtime.TimeoutMS) * time.Millisecond
	runCtx, cancelRun := context.WithTimeout(ctx, runTimeout)
	defer cancelRun()

	cmd := exec.CommandContext(runCtx, binPath)
	cmd.Dir = runDir
	cmd.Env = append(os.Environ(), "CM_INPUT="+intsToCSV(req.InputArray))

	return runAndParse(runCtx, cmd, compilerName, cfg.Runtime.MaxSteps, cfg.Runtime.MaxOutputBytes)
}

func (r *Runner) executeGo(ctx context.Context, runDir string, req ExecuteRequest, cfg config.MainConfig) ExecuteResult {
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
	if err := os.WriteFile(filepath.Join(runDir, "main.go"), []byte(code), 0o644); err != nil {
		return ExecuteResult{Status: "runtime_error", Engine: "go", Stderr: err.Error()}
	}

	totalTimeout := time.Duration(cfg.Runtime.CompileTimeoutMS+cfg.Runtime.TimeoutMS) * time.Millisecond
	runCtx, cancel := context.WithTimeout(ctx, totalTimeout)
	defer cancel()

	cmd := exec.CommandContext(runCtx, goBin, "run", ".")
	cmd.Dir = runDir
	cmd.Env = append(os.Environ(), "CGO_ENABLED=0", "CM_INPUT="+intsToCSV(req.InputArray))

	return runAndParse(runCtx, cmd, "go", cfg.Runtime.MaxSteps, cfg.Runtime.MaxOutputBytes)
}

func (r *Runner) executeJS(ctx context.Context, runDir string, req ExecuteRequest, cfg config.MainConfig) ExecuteResult {
	nodeBin, _, _ := r.findBinary("node")
	if nodeBin == "" {
		return ExecuteResult{Status: "runtime_error", Engine: "node", Stderr: "Node.js not found in PATH or libraries/bin"}
	}
	if err := os.WriteFile(filepath.Join(runDir, "main.js"), []byte(req.Code), 0o644); err != nil {
		return ExecuteResult{Status: "runtime_error", Engine: "node", Stderr: err.Error()}
	}
	runCtx, cancel := context.WithTimeout(ctx, time.Duration(cfg.Runtime.TimeoutMS)*time.Millisecond)
	defer cancel()
	cmd := exec.CommandContext(runCtx, nodeBin, filepath.Join(runDir, "main.js"))
	cmd.Dir = runDir
	cmd.Env = append(os.Environ(), "CM_INPUT="+intsToCSV(req.InputArray))
	return runAndParse(runCtx, cmd, "node", cfg.Runtime.MaxSteps, cfg.Runtime.MaxOutputBytes)
}

func (r *Runner) executePython(ctx context.Context, runDir string, req ExecuteRequest, cfg config.MainConfig) ExecuteResult {
	pyBin, pyName, _ := r.findBinary("python3", "python")
	if pyBin == "" {
		return ExecuteResult{Status: "runtime_error", Engine: "python", Stderr: "Python not found in PATH or libraries/bin"}
	}
	if err := os.WriteFile(filepath.Join(runDir, "main.py"), []byte(req.Code), 0o644); err != nil {
		return ExecuteResult{Status: "runtime_error", Engine: pyName, Stderr: err.Error()}
	}
	runCtx, cancel := context.WithTimeout(ctx, time.Duration(cfg.Runtime.TimeoutMS)*time.Millisecond)
	defer cancel()
	cmd := exec.CommandContext(runCtx, pyBin, filepath.Join(runDir, "main.py"))
	cmd.Dir = runDir
	cmd.Env = append(os.Environ(), "CM_INPUT="+intsToCSV(req.InputArray))
	return runAndParse(runCtx, cmd, pyName, cfg.Runtime.MaxSteps, cfg.Runtime.MaxOutputBytes)
}

func runAndParse(ctx context.Context, cmd *exec.Cmd, engine string, maxSteps, maxOut int) ExecuteResult {
	var stdoutBuf, stderrBuf bytes.Buffer
	cmd.Stdout = &limitedBuffer{buf: &stdoutBuf, max: maxOut}
	cmd.Stderr = &limitedBuffer{buf: &stderrBuf, max: maxOut}

	err := cmd.Run()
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

// executeBuiltinCppTracer provides a deterministic educational fallback when no local C++ compiler
// (g++/clang++) is installed, so users can still run and visualize C++ algorithm lessons out of the box.
func executeBuiltinCppTracer(req ExecuteRequest, maxSteps int) ExecuteResult {
	arr := append([]int(nil), req.InputArray...)
	// Check if user hardcoded an array literal inside main.cpp AND didn't pass CM_INPUT override
	if parsed := extractInlineVector(req.Code); len(parsed) > 0 && len(req.InputArray) == 0 {
		arr = parsed
	}

	lowerCode := strings.ToLower(req.Code)
	lowerLesson := strings.ToLower(req.LessonID + " " + req.UnitID)

	var steps []TraceStep
	stepNum := 0
	addStep := func(typ string, active, sorted []int, pivot int, vars map[string]any, msg string) {
		if len(steps) >= maxSteps {
			return
		}
		stepNum++
		cpArr := append([]int(nil), arr...)
		cpActive := append([]int(nil), active...)
		cpSorted := append([]int(nil), sorted...)
		steps = append(steps, TraceStep{
			Step:    stepNum,
			Type:    typ,
			Array:   cpArr,
			Active:  cpActive,
			Sorted:  cpSorted,
			Pivot:   pivot,
			Vars:    vars,
			Message: msg,
		})
	}

	addStep("init", nil, nil, -1, map[string]any{"n": len(arr)}, fmt.Sprintf("Initialized array of %d elements", len(arr)))

	switch {
	case strings.Contains(lowerLesson, "selection") || strings.Contains(lowerCode, "min_idx"):
		sorted := []int{}
		n := len(arr)
		for i := 0; i < n-1; i++ {
			minIdx := i
			for j := i + 1; j < n; j++ {
				addStep("compare", []int{minIdx, j}, sorted, minIdx, map[string]any{"i": i, "j": j, "min_idx": minIdx}, fmt.Sprintf("Compare arr[%d]=%d with min arr[%d]=%d", j, arr[j], minIdx, arr[minIdx]))
				if arr[j] < arr[minIdx] {
					minIdx = j
					addStep("mark", []int{minIdx}, sorted, minIdx, map[string]any{"i": i, "j": j, "min_idx": minIdx}, fmt.Sprintf("New minimum at index %d (%d)", minIdx, arr[minIdx]))
				}
			}
			if minIdx != i {
				arr[i], arr[minIdx] = arr[minIdx], arr[i]
				addStep("swap", []int{i, minIdx}, sorted, -1, map[string]any{"i": i, "min_idx": minIdx}, fmt.Sprintf("Swap arr[%d] and arr[%d]", i, minIdx))
			}
			sorted = append(sorted, i)
			addStep("sorted", nil, sorted, -1, map[string]any{"i": i}, fmt.Sprintf("Position %d finalized (%d)", i, arr[i]))
		}
		if n > 0 {
			sorted = append(sorted, n-1)
		}
		addStep("done", nil, sorted, -1, nil, "Selection sort complete")

	case strings.Contains(lowerLesson, "insertion") || strings.Contains(lowerCode, "key = arr[i]"):
		n := len(arr)
		sorted := []int{0}
		for i := 1; i < n; i++ {
			key := arr[i]
			j := i - 1
			addStep("mark", []int{i}, sorted, i, map[string]any{"i": i, "key": key}, fmt.Sprintf("Pick key arr[%d]=%d", i, key))
			for j >= 0 && arr[j] > key {
				addStep("compare", []int{j, j + 1}, sorted, -1, map[string]any{"i": i, "j": j, "key": key}, fmt.Sprintf("arr[%d]=%d > key=%d, shift right", j, arr[j], key))
				arr[j+1] = arr[j]
				addStep("set", []int{j + 1}, sorted, -1, map[string]any{"i": i, "j": j, "key": key}, fmt.Sprintf("Set arr[%d] = %d", j+1, arr[j+1]))
				j--
			}
			arr[j+1] = key
			sorted = append(sorted, i)
			addStep("set", []int{j + 1}, sorted, -1, map[string]any{"i": i, "pos": j + 1, "key": key}, fmt.Sprintf("Insert key %d at index %d", key, j+1))
		}
		allSorted := make([]int, n)
		for i := range allSorted {
			allSorted[i] = i
		}
		addStep("done", nil, allSorted, -1, nil, "Insertion sort complete")

	case strings.Contains(lowerLesson, "quick") || strings.Contains(lowerCode, "partition"):
		n := len(arr)
		sortedMap := make([]bool, n)
		collectSorted := func() []int {
			var s []int
			for idx, ok := range sortedMap {
				if ok {
					s = append(s, idx)
				}
			}
			return s
		}
		var qsort func(lo, hi int)
		qsort = func(lo, hi int) {
			if lo >= hi {
				if lo == hi && lo >= 0 && lo < n {
					sortedMap[lo] = true
				}
				return
			}
			pivot := arr[hi]
			i := lo
			addStep("mark", []int{hi}, collectSorted(), hi, map[string]any{"low": lo, "high": hi, "pivot": pivot}, fmt.Sprintf("Choose pivot arr[%d]=%d", hi, pivot))
			for j := lo; j < hi; j++ {
				addStep("compare", []int{j, hi}, collectSorted(), hi, map[string]any{"i": i, "j": j, "pivot": pivot}, fmt.Sprintf("Compare arr[%d]=%d with pivot %d", j, arr[j], pivot))
				if arr[j] < pivot {
					if i != j {
						arr[i], arr[j] = arr[j], arr[i]
						addStep("swap", []int{i, j}, collectSorted(), hi, map[string]any{"i": i, "j": j}, fmt.Sprintf("Swap arr[%d] and arr[%d]", i, j))
					}
					i++
				}
			}
			if i != hi {
				arr[i], arr[hi] = arr[hi], arr[i]
				addStep("swap", []int{i, hi}, collectSorted(), i, map[string]any{"pivot_pos": i}, fmt.Sprintf("Place pivot at index %d", i))
			}
			sortedMap[i] = true
			addStep("sorted", nil, collectSorted(), i, map[string]any{"pivot_pos": i}, fmt.Sprintf("Pivot %d locked at index %d", arr[i], i))
			qsort(lo, i-1)
			qsort(i+1, hi)
		}
		qsort(0, n-1)
		allSorted := make([]int, n)
		for i := range allSorted {
			allSorted[i] = i
		}
		addStep("done", nil, allSorted, -1, nil, "Quick sort complete")

	default:
		// Bubble sort default tracer (also respects descending if `arr[j] < arr[j + 1]` is written!)
		desc := strings.Contains(lowerCode, "arr[j] < arr[j + 1]") || strings.Contains(lowerCode, "arr[j]<arr[j+1]")
		n := len(arr)
		var sorted []int
		for i := 0; i < n-1; i++ {
			swapped := false
			for j := 0; j < n-1-i; j++ {
				addStep("compare", []int{j, j + 1}, sorted, -1, map[string]any{"i": i, "j": j}, fmt.Sprintf("Compare arr[%d]=%d and arr[%d]=%d", j, arr[j], j+1, arr[j+1]))
				needSwap := arr[j] > arr[j+1]
				if desc {
					needSwap = arr[j] < arr[j+1]
				}
				if needSwap {
					arr[j], arr[j+1] = arr[j+1], arr[j]
					swapped = true
					addStep("swap", []int{j, j + 1}, sorted, -1, map[string]any{"i": i, "j": j}, fmt.Sprintf("Swap arr[%d] <-> arr[%d]", j, j+1))
				}
			}
			sorted = append(sorted, n-1-i)
			addStep("sorted", nil, sorted, -1, map[string]any{"pass": i + 1}, fmt.Sprintf("Pass %d complete: index %d sorted", i+1, n-1-i))
			if !swapped {
				for k := n - 2 - i; k >= 0; k-- {
					sorted = append(sorted, k)
				}
				break
			}
		}
		if n > 0 && len(sorted) < n {
			sorted = append(sorted, 0)
		}
		addStep("done", nil, sorted, -1, nil, fmt.Sprintf("Bubble sort finished: %v", arr))
	}

	return ExecuteResult{
		Status:  "ok",
		Engine:  "builtin-cpp-tracer",
		Steps:   steps,
		Stdout:  fmt.Sprintf("Result: %v\n", arr),
		Warning: "No native C++ compiler (g++/clang++) found in libraries/bin/" + config.PlatformArchKey() + " or PATH; executed via built-in educational C++ tracer.",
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
