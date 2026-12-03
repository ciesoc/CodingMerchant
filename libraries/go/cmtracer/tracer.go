package cmtracer

import (
	"encoding/json"
	"fmt"
	"os"
	"strconv"
	"strings"
)

type Snapshot struct {
	Step    int            `json:"step"`
	Type    string         `json:"type"`
	Array   []int          `json:"array"`
	Active  []int          `json:"active,omitempty"`
	Sorted  []int          `json:"sorted,omitempty"`
	Pivot   int            `json:"pivot"`
	Vars    map[string]any `json:"vars,omitempty"`
	Message string         `json:"message,omitempty"`
}

var stepSeq int

// ReadInput parses CM_INPUT environment variable or returns fallback slice.
func ReadInput(fallback []int) []int {
	raw := strings.TrimSpace(os.Getenv("CM_INPUT"))
	if raw == "" {
		out := make([]int, len(fallback))
		copy(out, fallback)
		return out
	}
	parts := strings.Split(raw, ",")
	var out []int
	for _, p := range parts {
		p = strings.TrimSpace(p)
		if p == "" {
			continue
		}
		if v, err := strconv.Atoi(p); err == nil {
			out = append(out, v)
		}
	}
	if len(out) == 0 {
		out = append([]int(nil), fallback...)
	}
	return out
}

func Emit(typ string, arr, active, sorted []int, pivot int, vars map[string]any, msg string) {
	stepSeq++
	cpArr := append([]int(nil), arr...)
	cpActive := append([]int(nil), active...)
	cpSorted := append([]int(nil), sorted...)

	snap := Snapshot{
		Step:    stepSeq,
		Type:    typ,
		Array:   cpArr,
		Active:  cpActive,
		Sorted:  cpSorted,
		Pivot:   pivot,
		Vars:    vars,
		Message: msg,
	}
	b, _ := json.Marshal(snap)
	fmt.Println("__CM_TRACE__:" + string(b))
}

func Init(arr []int, msg string) {
	Emit("init", arr, nil, nil, -1, map[string]any{"n": len(arr)}, msg)
}

func Compare(arr []int, i, j int, sorted []int, vars map[string]any, msg string) {
	Emit("compare", arr, []int{i, j}, sorted, -1, vars, msg)
}

func Swap(arr []int, i, j int, sorted []int, vars map[string]any, msg string) {
	Emit("swap", arr, []int{i, j}, sorted, -1, vars, msg)
}

func Sorted(arr []int, sorted []int, vars map[string]any, msg string) {
	Emit("sorted", arr, nil, sorted, -1, vars, msg)
}

func Done(arr []int, sorted []int, msg string) {
	Emit("done", arr, nil, sorted, -1, nil, msg)
}
