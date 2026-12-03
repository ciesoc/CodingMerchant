package runner

import (
	"context"
	"encoding/json"
	"os"
	"path/filepath"
	"strings"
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

func TestExecuteUserCppLineTracking(t *testing.T) {
	userCpp := `#include <algorithm>
#include <vector>

void bubbleSort(std::vector<int>& arr) {
    int n = static_cast<int>(arr.size());
    for (int i = 0; i < n - 1; ++i) {
        bool swapped = false;
        for (int j = 0; j < n - 1 - i; ++j) {
            if (arr[j] > arr[j + 1]) {
                std::swap(arr[j], arr[j + 1]);
                swapped = true;
            }
        }
        if (!swapped) break;
    }
}`
	res := executeBuiltinCppTracer(ExecuteRequest{
		PackageID:  "cpp_standard",
		UnitID:     "01_sorting",
		LessonID:   "01_bubble_sort",
		Language:   "C++",
		CodeMode:   "user",
		Code:       userCpp,
		InputArray: []int{5, 2, 4},
	}, 500)
	if res.Status != "ok" {
		t.Fatalf("expected ok, got %s", res.Status)
	}
	var sawCompareLine9, sawSwapLine10 bool
	for _, st := range res.Steps {
		if st.Type == "compare" && st.Line == 9 {
			sawCompareLine9 = true
		}
		if st.Type == "swap" && st.Line == 10 && len(st.Lines) == 2 && st.Lines[1] == 11 {
			sawSwapLine10 = true
		}
	}
	if !sawCompareLine9 || !sawSwapLine10 {
		t.Fatalf("expected compare line 9 (%v) and swap lines [10,11] (%v), steps=%+v", sawCompareLine9, sawSwapLine10, res.Steps)
	}
}

func TestExecuteUserGoSnippet(t *testing.T) {
	tmp := t.TempDir()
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

	userGo := `package main

func bubbleSort(arr []int) {
	n := len(arr)
	for i := 0; i < n-1; i++ {
		swapped := false
		for j := 0; j < n-1-i; j++ {
			if arr[j] > arr[j+1] {
				arr[j], arr[j+1] = arr[j+1], arr[j]
				swapped = true
			}
		}
		if !swapped {
			break
		}
	}
}`
	res := run.Execute(context.Background(), ExecuteRequest{
		PackageID:  "go_standard",
		UnitID:     "01_sorting",
		LessonID:   "01_bubble_sort",
		Language:   "Go",
		CodeMode:   "user",
		Code:       userGo,
		InputArray: []int{9, 2, 7},
	})
	if res.Status != "ok" {
		t.Fatalf("expected ok, got %s: stderr=%s", res.Status, res.Stderr)
	}
	if len(res.Steps) < 4 {
		t.Fatalf("expected traced steps for user.go, got %d", len(res.Steps))
	}
	var sawCompare8 bool
	for _, st := range res.Steps {
		if st.Type == "compare" && st.Line == 8 {
			sawCompare8 = true
		}
	}
	if !sawCompare8 {
		t.Fatalf("expected compare on line 8, got %+v", res.Steps)
	}
}

func TestAllStandardPackages32Algorithms(t *testing.T) {
	rootDir, err := filepath.Abs(filepath.Join("..", ".."))
	if err != nil {
		t.Fatal(err)
	}
	cfgMgr := config.NewManager(rootDir)
	run := New(rootDir, cfgMgr)

	type lessonMeta struct {
		Title        string           `json:"title"`
		Entry        string           `json:"entry"`
		UserEntry    string           `json:"user_entry"`
		Language     string           `json:"language"`
		DefaultInput []int            `json:"default_input"`
		LineMap      map[string][]int `json:"line_map"`
	}

	pkgIDs := []string{"cpp_standard", "c_standard", "python_standard", "java_standard"}
	var baselineIDs []string

	for _, pkgID := range pkgIDs {
		pkgDir := filepath.Join(rootDir, "resources", "codes", pkgID)
		unitEntries, err := os.ReadDir(pkgDir)
		if err != nil {
			t.Fatalf("failed reading package %s: %v", pkgID, err)
		}
		var currentIDs []string
		for _, uEnt := range unitEntries {
			if !uEnt.IsDir() {
				continue
			}
			unitID := uEnt.Name()
			lessonEntries, err := os.ReadDir(filepath.Join(pkgDir, unitID))
			if err != nil {
				t.Fatalf("failed reading unit %s/%s: %v", pkgID, unitID, err)
			}
			for _, lEnt := range lessonEntries {
				if !lEnt.IsDir() {
					continue
				}
				lessonID := lEnt.Name()
				currentIDs = append(currentIDs, unitID+"/"+lessonID)

				lessonPath := filepath.Join(pkgDir, unitID, lessonID)
				rawMeta, err := os.ReadFile(filepath.Join(lessonPath, "lesson.json"))
				if err != nil {
					t.Fatalf("%s/%s/%s missing lesson.json: %v", pkgID, unitID, lessonID, err)
				}
				var meta lessonMeta
				if err := json.Unmarshal(rawMeta, &meta); err != nil {
					t.Fatalf("%s/%s/%s invalid lesson.json: %v", pkgID, unitID, lessonID, err)
				}
				if len(meta.DefaultInput) == 0 {
					t.Fatalf("%s/%s/%s empty default_input", pkgID, unitID, lessonID)
				}
				if len(meta.LineMap) == 0 {
					t.Fatalf("%s/%s/%s empty line_map", pkgID, unitID, lessonID)
				}

				userBytes, err := os.ReadFile(filepath.Join(lessonPath, meta.UserEntry))
				if err != nil {
					t.Fatalf("%s/%s/%s missing user entry %s: %v", pkgID, unitID, lessonID, meta.UserEntry, err)
				}
				mainBytes, err := os.ReadFile(filepath.Join(lessonPath, meta.Entry))
				if err != nil {
					t.Fatalf("%s/%s/%s missing main entry %s: %v", pkgID, unitID, lessonID, meta.Entry, err)
				}

				numUserLines := strings.Count(strings.ReplaceAll(string(userBytes), "\r\n", "\n"), "\n")
				if !strings.HasSuffix(string(userBytes), "\n") {
					numUserLines++
				}
				for key, lines := range meta.LineMap {
					for _, ln := range lines {
						if ln < 1 || ln > numUserLines {
							t.Fatalf("%s/%s/%s line_map[%s]=%d out of range [1..%d]", pkgID, unitID, lessonID, key, ln, numUserLines)
						}
					}
				}

				// 1. Test user mode
				uRes := run.Execute(context.Background(), ExecuteRequest{
					PackageID:  pkgID,
					UnitID:     unitID,
					LessonID:   lessonID,
					Language:   meta.Language,
					CodeMode:   "user",
					Code:       string(userBytes),
					InputArray: meta.DefaultInput,
				})
				if uRes.Status != "ok" {
					t.Fatalf("[%s %s/%s user] status=%s stderr=%s", pkgID, unitID, lessonID, uRes.Status, uRes.Stderr)
				}
				if len(uRes.Steps) < 3 {
					t.Fatalf("[%s %s/%s user] too few steps: %d", pkgID, unitID, lessonID, len(uRes.Steps))
				}

				// 2. Test underlying main mode
				mRes := run.Execute(context.Background(), ExecuteRequest{
					PackageID:  pkgID,
					UnitID:     unitID,
					LessonID:   lessonID,
					Language:   meta.Language,
					CodeMode:   "underlying",
					Code:       string(mainBytes),
					InputArray: meta.DefaultInput,
				})
				if mRes.Status != "ok" {
					t.Fatalf("[%s %s/%s main] status=%s stderr=%s", pkgID, unitID, lessonID, mRes.Status, mRes.Stderr)
				}
				if len(mRes.Steps) < 3 {
					t.Fatalf("[%s %s/%s main] too few steps: %d", pkgID, unitID, lessonID, len(mRes.Steps))
				}
			}
		}

		var sharedIDs []string
		for _, id := range currentIDs {
			if !strings.HasPrefix(id, "07_recursion_tree/") {
				sharedIDs = append(sharedIDs, id)
			}
		}
		if len(sharedIDs) != 32 {
			t.Fatalf("package %s expected 32 shared core lessons, got %d", pkgID, len(sharedIDs))
		}
		if pkgID == "cpp_standard" && len(currentIDs) < 33 {
			t.Fatalf("cpp_standard expected >=33 lessons (32 core + fibonacci tree), got %d", len(currentIDs))
		}
		if len(baselineIDs) == 0 {
			baselineIDs = sharedIDs
		} else {
			for i := range baselineIDs {
				if baselineIDs[i] != sharedIDs[i] {
					t.Fatalf("package %s lesson mismatch at %d: got %s want %s", pkgID, i, sharedIDs[i], baselineIDs[i])
				}
			}
		}
	}
}

func TestExecuteCppFibonacciTree(t *testing.T) {
	rootDir, err := filepath.Abs(filepath.Join("..", ".."))
	if err != nil {
		t.Fatal(err)
	}
	userCode, err := os.ReadFile(filepath.Join(rootDir, "resources", "codes", "cpp_standard", "07_recursion_tree", "01_fibonacci_tree", "user.cpp"))
	if err != nil {
		t.Fatal(err)
	}

	res := executeBuiltinCppTracer(ExecuteRequest{
		PackageID:  "cpp_standard",
		UnitID:     "07_recursion_tree",
		LessonID:   "01_fibonacci_tree",
		Language:   "C++",
		CodeMode:   "user",
		Code:       string(userCode),
		InputArray: []int{5},
	}, 2000)

	if res.Status != "ok" {
		t.Fatalf("expected ok, got %s (%s)", res.Status, res.Stderr)
	}
	if len(res.Steps) < 20 {
		t.Fatalf("expected >=20 steps for fib(5) tree, got %d", len(res.Steps))
	}
	last := res.Steps[len(res.Steps)-1]
	if last.Tree == nil {
		t.Fatal("expected TreeSnapshot on final step")
	}
	if len(last.Tree.Nodes) != 15 {
		t.Fatalf("expected 15 binary tree nodes for fib(5), got %d", len(last.Tree.Nodes))
	}
	if len(last.Array) == 0 || last.Array[0] != 5 {
		t.Fatalf("expected fib(5) = 5, got %v", last.Array)
	}

	var sawLine5, sawLine6, sawLine3, sawLine7 bool
	for _, st := range res.Steps {
		if st.Tree == nil {
			t.Fatalf("step %d missing TreeSnapshot", st.Step)
		}
		if st.Type == "mark" && st.Line == 5 {
			sawLine5 = true
		}
		if st.Type == "mark" && st.Line == 6 {
			sawLine6 = true
		}
		if st.Type == "sorted" && st.Line == 3 {
			sawLine3 = true
		}
		if st.Type == "set" && st.Line == 7 {
			sawLine7 = true
		}
	}
	if !sawLine5 || !sawLine6 || !sawLine3 || !sawLine7 {
		t.Fatalf("expected line tracking on [3,5,6,7], got 3=%v 5=%v 6=%v 7=%v", sawLine3, sawLine5, sawLine6, sawLine7)
	}
}

func TestExecuteBuiltinVisualModes(t *testing.T) {
	cases := []struct {
		unit      string
		lesson    string
		input     []int
		wantMode  string
		checkStep func(t *testing.T, steps []TraceStep)
	}{
		{
			unit:     "01_sorting",
			lesson:   "07_heap_sort",
			input:    []int{19, 7, 15, 3, 25, 11, 2},
			wantMode: "heap",
			checkStep: func(t *testing.T, steps []TraceStep) {
				var sawTree bool
				for _, st := range steps {
					if st.Tree != nil && len(st.Tree.Nodes) == 7 {
						sawTree = true
						break
					}
				}
				if !sawTree {
					t.Fatal("heap_sort expected TreeSnapshot with 7 nodes")
				}
			},
		},
		{
			unit:     "01_sorting",
			lesson:   "09_radix_sort",
			input:    []int{170, 45, 75, 90, 802, 24, 2, 66},
			wantMode: "bars",
			checkStep: func(t *testing.T, steps []TraceStep) {
				var sawBuckets bool
				for _, st := range steps {
					if st.Visual != nil && len(st.Visual.Buckets) == 10 {
						sawBuckets = true
						break
					}
				}
				if !sawBuckets {
					t.Fatal("radix_sort expected 10 digit buckets in VisualMeta")
				}
			},
		},
		{
			unit:     "04_prefix_greedy",
			lesson:   "03_kadane_max_subarray",
			input:    []int{-2, 1, -3, 4, -1, 2, 1, -5, 4},
			wantMode: "bars",
			checkStep: func(t *testing.T, steps []TraceStep) {
				last := steps[len(steps)-1]
				if last.Visual == nil || !last.Visual.Signed || len(last.Visual.BestRange) != 2 {
					t.Fatalf("kadane expected Signed=true and BestRange, got %+v", last.Visual)
				}
			},
		},
		{
			unit:     "04_prefix_greedy",
			lesson:   "04_stock_best_time",
			input:    []int{7, 1, 5, 3, 6, 4, 9, 2},
			wantMode: "line_chart",
		},
		{
			unit:     "04_prefix_greedy",
			lesson:   "05_jump_game",
			input:    []int{2, 3, 1, 1, 4, 2, 1},
			wantMode: "jump_track",
		},
		{
			unit:     "05_dp",
			lesson:   "01_climbing_stairs",
			input:    []int{1, 1, 0, 0, 0, 0, 0, 0},
			wantMode: "dp_stairs",
		},
		{
			unit:     "05_dp",
			lesson:   "02_house_robber",
			input:    []int{2, 7, 9, 3, 1, 8, 4},
			wantMode: "dp_cards",
		},
		{
			unit:     "05_dp",
			lesson:   "03_coin_change",
			input:    []int{1, 2, 5},
			wantMode: "dp_coins",
		},
		{
			unit:     "06_math_bit_stack",
			lesson:   "01_gcd_array",
			input:    []int{48, 36, 60, 24, 84, 18},
			wantMode: "gcd_flow",
		},
		{
			unit:     "06_math_bit_stack",
			lesson:   "02_next_greater_element",
			input:    []int{4, 5, 2, 10, 8, 12, 3},
			wantMode: "stack",
			checkStep: func(t *testing.T, steps []TraceStep) {
				var sawStack bool
				for _, st := range steps {
					if st.Visual != nil && len(st.Visual.Stack) > 0 {
						sawStack = true
						break
					}
				}
				if !sawStack {
					t.Fatal("next_greater_element expected non-empty Visual.Stack")
				}
			},
		},
		{
			unit:     "06_math_bit_stack",
			lesson:   "03_sieve_of_eratosthenes",
			input:    []int{0, 0, 1, 1, 1, 1, 1, 1, 1, 1, 1, 1, 1, 1, 1, 1},
			wantMode: "sieve_grid",
		},
		{
			unit:     "07_recursion_tree",
			lesson:   "01_fibonacci_tree",
			input:    []int{5},
			wantMode: "tree",
		},
	}

	for _, tc := range cases {
		t.Run(tc.lesson, func(t *testing.T) {
			res := executeBuiltinCppTracer(ExecuteRequest{
				PackageID:  "cpp_standard",
				UnitID:     tc.unit,
				LessonID:   tc.lesson,
				Language:   "C++",
				CodeMode:   "user",
				Code:       "// test",
				InputArray: tc.input,
			}, 2000)
			if res.Status != "ok" {
				t.Fatalf("status=%s stderr=%s", res.Status, res.Stderr)
			}
			if len(res.Steps) < 2 {
				t.Fatalf("expected >=2 steps, got %d", len(res.Steps))
			}
			last := res.Steps[len(res.Steps)-1]
			if last.Visual == nil || last.Visual.Mode != tc.wantMode {
				t.Fatalf("expected Visual.Mode=%q, got %+v", tc.wantMode, last.Visual)
			}
			if tc.checkStep != nil {
				tc.checkStep(t, res.Steps)
			}
		})
	}
}
