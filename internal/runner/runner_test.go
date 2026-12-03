package runner

import (
	"context"
	"os"
	"path/filepath"
	"testing"

	"CodingMerchant/internal/config"
)

func TestExecuteCppBuiltinFallback(t *testing.T) {
	tmp := t.TempDir()
	cfgMgr := config.NewManager(tmp)
	run := New(tmp, cfgMgr)

	res := executeBuiltinCppTracer(ExecuteRequest{
		PackageID:  "cpp_standard",
		UnitID:     "01_sorting",
		LessonID:   "01_bubble_sort",
		Language:   "C++",
		Code:       "// bubble sort",
		InputArray: []int{5, 1, 4, 2, 8},
	}, 1000)

	if res.Status != "ok" {
		t.Fatalf("expected ok, got %s (%s)", res.Status, res.Stderr)
	}
	if len(res.Steps) < 5 {
		t.Fatalf("expected >=5 trace steps, got %d", len(res.Steps))
	}
	last := res.Steps[len(res.Steps)-1]
	want := []int{1, 2, 4, 5, 8}
	for i := range want {
		if last.Array[i] != want[i] {
			t.Fatalf("final array mismatch at %d: got %v want %v", i, last.Array, want)
		}
	}
	_ = run
}

func TestExecuteGoSandbox(t *testing.T) {
	tmp := t.TempDir()
	// Copy libraries/go/cmtracer into temp root
	cmDir := filepath.Join(tmp, "libraries", "go", "cmtracer")
	if err := os.MkdirAll(cmDir, 0o755); err != nil {
		t.Fatal(err)
	}
	srcTracer, err := os.ReadFile(filepath.Join("..", "..", "libraries", "go", "cmtracer", "tracer.go"))
	if err != nil {
		t.Fatal(err)
	}
	if err := os.WriteFile(filepath.Join(cmDir, "tracer.go"), srcTracer, 0o644); err != nil {
		t.Fatal(err)
	}

	cfgMgr := config.NewManager(tmp)
	run := New(tmp, cfgMgr)
	if tc := run.DetectToolchains()["go"]; !tc.Available {
		t.Skip("go toolchain not detected in test environment")
	}

	goCode := `package main
import "cmtracer"
func main() {
	arr := cmtracer.ReadInput([]int{3, 1, 2})
	cmtracer.Init(arr, "start")
	arr[0], arr[1] = arr[1], arr[0]
	cmtracer.Swap(arr, 0, 1, nil, nil, "swap 0 and 1")
	cmtracer.Done(arr, []int{0, 1, 2}, "done")
}`
	res := run.Execute(context.Background(), ExecuteRequest{
		Language:   "Go",
		Code:       goCode,
		InputArray: []int{9, 4, 7},
	})
	if res.Status != "ok" {
		t.Fatalf("expected ok, got %s: stderr=%s", res.Status, res.Stderr)
	}
	if len(res.Steps) != 3 {
		t.Fatalf("expected 3 steps, got %d", len(res.Steps))
	}
	if res.Steps[1].Array[0] != 4 || res.Steps[1].Array[1] != 9 {
		t.Fatalf("unexpected swapped array: %v", res.Steps[1].Array)
	}
}
