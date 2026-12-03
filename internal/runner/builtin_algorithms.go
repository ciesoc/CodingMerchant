package runner

import (
	"fmt"
	"strings"

	"CodingMerchant/internal/config"
)

func executeBuiltinAlgoTracer(req ExecuteRequest, maxSteps int, engine, warning string) ExecuteResult {
	arr := append([]int(nil), req.InputArray...)
	if parsed := extractInlineVector(req.Code); len(parsed) > 0 && len(req.InputArray) == 0 {
		arr = parsed
	}
	if len(arr) == 0 {
		arr = []int{64, 34, 25, 12, 22, 11, 90}
	}

	lowerCode := strings.ToLower(req.Code)
	lowerLesson := strings.ToLower(req.LessonID + " " + req.UnitID)
	hints := analyzeCodeLines(req.Code)

	var steps []TraceStep
	stepNum := 0

	cloneVisual := func(v *VisualMeta) *VisualMeta {
		if v == nil {
			return nil
		}
		cp := &VisualMeta{
			Mode:     v.Mode,
			Signed:   v.Signed,
			AuxLabel: v.AuxLabel,
			Badge:    v.Badge,
		}
		if len(v.Pointers) > 0 {
			cp.Pointers = append([]PointerTag(nil), v.Pointers...)
		}
		if len(v.Range) > 0 {
			cp.Range = append([]int(nil), v.Range...)
		}
		if len(v.AuxArray) > 0 {
			cp.AuxArray = append([]int(nil), v.AuxArray...)
		}
		if len(v.Stack) > 0 {
			cp.Stack = append([]int(nil), v.Stack...)
		}
		if len(v.StackVals) > 0 {
			cp.StackVals = append([]int(nil), v.StackVals...)
		}
		if len(v.BestRange) > 0 {
			cp.BestRange = append([]int(nil), v.BestRange...)
		}
		if len(v.Buckets) > 0 {
			cp.Buckets = make([]BucketItem, len(v.Buckets))
			for i, b := range v.Buckets {
				cp.Buckets[i] = BucketItem{
					Label:  b.Label,
					Values: append([]int(nil), b.Values...),
					Count:  b.Count,
					Active: b.Active,
				}
			}
		}
		return cp
	}

	addVis := func(typ string, active, sorted []int, pivot int, vars map[string]any, vis *VisualMeta, tree *TreeSnapshot, msg string) {
		if len(steps) >= maxSteps {
			return
		}
		stepNum++
		cpArr := append([]int(nil), arr...)
		cpActive := append([]int(nil), active...)
		cpSorted := append([]int(nil), sorted...)
		isPivotSwap := strings.Contains(strings.ToLower(msg), "pivot")
		lines := hints.linesFor(typ, isPivotSwap)
		primaryLine := 0
		if len(lines) > 0 {
			primaryLine = lines[0]
		}
		steps = append(steps, TraceStep{
			Step:    stepNum,
			Type:    typ,
			Array:   cpArr,
			Active:  cpActive,
			Sorted:  cpSorted,
			Pivot:   pivot,
			Line:    primaryLine,
			Lines:   append([]int(nil), lines...),
			Vars:    vars,
			Tree:    tree,
			Visual:  cloneVisual(vis),
			Message: msg,
		})
	}

	allIdx := func(n int) []int {
		out := make([]int, n)
		for i := 0; i < n; i++ {
			out[i] = i
		}
		return out
	}

	buildHeapTree := func(heapSize int, active []int) *TreeSnapshot {
		if len(arr) == 0 {
			return nil
		}
		actMap := make(map[int]bool, len(active))
		activeID := -1
		for _, id := range active {
			actMap[id] = true
			if activeID == -1 {
				activeID = id
			}
		}
		nodes := make([]TreeNode, len(arr))
		for i, v := range arr {
			parent := -1
			side := ""
			if i > 0 {
				parent = (i - 1) / 2
				if i%2 == 1 {
					side = "L"
				} else {
					side = "R"
				}
			}
			depth := 0
			for x := i + 1; x > 1; x >>= 1 {
				depth++
			}
			state := "pending"
			if i >= heapSize {
				state = "done"
			} else if actMap[i] {
				state = "active"
			}
			nodes[i] = TreeNode{
				ID:     i,
				Parent: parent,
				Side:   side,
				Label:  fmt.Sprintf("%d", v),
				Value:  fmt.Sprintf("[%d]", i),
				State:  state,
				Depth:  depth,
			}
		}
		return &TreeSnapshot{
			RootLabel: fmt.Sprintf("heap(%d/%d)", heapSize, len(arr)),
			Nodes:     nodes,
			ActiveID:  activeID,
		}
	}

	switch {
	// --- Unit 01: Sorting (10) ---
	case strings.Contains(lowerLesson, "selection") || (!strings.Contains(lowerLesson, "sort") && strings.Contains(lowerCode, "min_idx")):
		addVis("init", nil, nil, -1, map[string]any{"n": len(arr)}, &VisualMeta{Mode: "bars", Badge: "Selection Sort"}, nil, fmt.Sprintf("Initialized array of %d elements", len(arr)))
		n := len(arr)
		var sorted []int
		for i := 0; i < n-1; i++ {
			minIdx := i
			for j := i + 1; j < n; j++ {
				ptrs := []PointerTag{{Index: i, Label: "i"}, {Index: minIdx, Label: "min", Color: "pivot"}, {Index: j, Label: "j", Color: "compare"}}
				addVis("compare", []int{minIdx, j}, sorted, minIdx, map[string]any{"i": i, "j": j, "min_idx": minIdx}, &VisualMeta{Mode: "bars", Pointers: ptrs, Range: []int{i, n - 1}, Badge: fmt.Sprintf("min=%d", arr[minIdx])}, nil, fmt.Sprintf("Compare arr[%d]=%d with min arr[%d]=%d", j, arr[j], minIdx, arr[minIdx]))
				if arr[j] < arr[minIdx] {
					minIdx = j
					ptrs = []PointerTag{{Index: i, Label: "i"}, {Index: minIdx, Label: "min", Color: "pivot"}}
					addVis("mark", []int{minIdx}, sorted, minIdx, map[string]any{"i": i, "j": j, "min_idx": minIdx}, &VisualMeta{Mode: "bars", Pointers: ptrs, Range: []int{i, n - 1}, Badge: fmt.Sprintf("new min=%d", arr[minIdx])}, nil, fmt.Sprintf("New minimum at index %d (%d)", minIdx, arr[minIdx]))
				}
			}
			if minIdx != i {
				arr[i], arr[minIdx] = arr[minIdx], arr[i]
				addVis("swap", []int{i, minIdx}, sorted, -1, map[string]any{"i": i, "min_idx": minIdx}, &VisualMeta{Mode: "bars", Pointers: []PointerTag{{Index: i, Label: "i", Color: "swap"}, {Index: minIdx, Label: "min", Color: "swap"}}, Range: []int{i, n - 1}}, nil, fmt.Sprintf("Swap arr[%d] and arr[%d]", i, minIdx))
			}
			sorted = append(sorted, i)
			addVis("sorted", nil, sorted, -1, map[string]any{"i": i}, &VisualMeta{Mode: "bars", Pointers: []PointerTag{{Index: i, Label: "done", Color: "sorted"}}}, nil, fmt.Sprintf("Position %d finalized (%d)", i, arr[i]))
		}
		if n > 0 {
			sorted = append(sorted, n-1)
		}
		addVis("done", nil, sorted, -1, nil, &VisualMeta{Mode: "bars", Badge: "Sorted"}, nil, "Selection sort complete")

	case strings.Contains(lowerLesson, "insertion"):
		addVis("init", nil, nil, -1, map[string]any{"n": len(arr)}, &VisualMeta{Mode: "bars", Badge: "Insertion Sort"}, nil, "Initialized array for Insertion Sort")
		n := len(arr)
		sorted := []int{}
		if n > 0 {
			sorted = append(sorted, 0)
		}
		for i := 1; i < n; i++ {
			key := arr[i]
			j := i - 1
			addVis("mark", []int{i}, sorted, i, map[string]any{"i": i, "key": key}, &VisualMeta{Mode: "bars", Pointers: []PointerTag{{Index: i, Label: "key", Color: "pivot"}}, Range: []int{0, i}, Badge: fmt.Sprintf("key = %d", key)}, nil, fmt.Sprintf("Pick key arr[%d]=%d", i, key))
			for j >= 0 && arr[j] > key {
				addVis("compare", []int{j, j + 1}, sorted, -1, map[string]any{"i": i, "j": j, "key": key}, &VisualMeta{Mode: "bars", Pointers: []PointerTag{{Index: j, Label: "j", Color: "compare"}, {Index: i, Label: "i", Color: "pivot"}}, Range: []int{0, i}, Badge: fmt.Sprintf("key = %d", key)}, nil, fmt.Sprintf("arr[%d]=%d > key=%d, shift right", j, arr[j], key))
				arr[j+1] = arr[j]
				addVis("set", []int{j + 1}, sorted, -1, map[string]any{"i": i, "j": j, "key": key}, &VisualMeta{Mode: "bars", Pointers: []PointerTag{{Index: j + 1, Label: "shift", Color: "swap"}}, Range: []int{0, i}, Badge: fmt.Sprintf("key = %d", key)}, nil, fmt.Sprintf("Set arr[%d] = %d", j+1, arr[j+1]))
				j--
			}
			arr[j+1] = key
			sorted = append(sorted, i)
			addVis("set", []int{j + 1}, sorted, -1, map[string]any{"i": i, "pos": j + 1, "key": key}, &VisualMeta{Mode: "bars", Pointers: []PointerTag{{Index: j + 1, Label: "ins", Color: "sorted"}}, Range: []int{0, i}, Badge: fmt.Sprintf("insert %d @ %d", key, j+1)}, nil, fmt.Sprintf("Insert key %d at index %d", key, j+1))
		}
		addVis("done", nil, allIdx(n), -1, nil, &VisualMeta{Mode: "bars", Badge: "Sorted"}, nil, "Insertion sort complete")

	case strings.Contains(lowerLesson, "shell"):
		addVis("init", nil, nil, -1, map[string]any{"n": len(arr)}, &VisualMeta{Mode: "bars", Badge: "Shell Sort"}, nil, "Initialized array for Shell Sort")
		n := len(arr)
		for gap := n / 2; gap > 0; gap /= 2 {
			addVis("mark", nil, nil, -1, map[string]any{"gap": gap}, &VisualMeta{Mode: "bars", Badge: fmt.Sprintf("gap = %d", gap)}, nil, fmt.Sprintf("Start pass with gap = %d", gap))
			for i := gap; i < n; i++ {
				temp := arr[i]
				j := i
				for j >= gap {
					ptrs := []PointerTag{{Index: j - gap, Label: "j-gap", Color: "compare"}, {Index: j, Label: "j", Color: "pivot"}}
					addVis("compare", []int{j - gap, j}, nil, -1, map[string]any{"gap": gap, "i": i, "j": j, "temp": temp}, &VisualMeta{Mode: "bars", Pointers: ptrs, Badge: fmt.Sprintf("gap = %d · temp = %d", gap, temp)}, nil, fmt.Sprintf("Compare arr[%d]=%d with temp=%d", j-gap, arr[j-gap], temp))
					if arr[j-gap] > temp {
						arr[j] = arr[j-gap]
						addVis("set", []int{j}, nil, -1, map[string]any{"gap": gap, "j": j}, &VisualMeta{Mode: "bars", Pointers: []PointerTag{{Index: j, Label: "j", Color: "swap"}}, Badge: fmt.Sprintf("gap = %d · temp = %d", gap, temp)}, nil, fmt.Sprintf("Shift arr[%d] -> arr[%d]", j-gap, j))
						j -= gap
					} else {
						break
					}
				}
				arr[j] = temp
				addVis("set", []int{j}, nil, -1, map[string]any{"gap": gap, "pos": j, "temp": temp}, &VisualMeta{Mode: "bars", Pointers: []PointerTag{{Index: j, Label: "put", Color: "swap"}}, Badge: fmt.Sprintf("gap = %d", gap)}, nil, fmt.Sprintf("Place temp=%d at arr[%d]", temp, j))
			}
		}
		addVis("done", nil, allIdx(n), -1, nil, &VisualMeta{Mode: "bars", Badge: "Sorted"}, nil, fmt.Sprintf("Shell sort complete: %v", arr))

	case strings.Contains(lowerLesson, "merge"):
		addVis("init", nil, nil, -1, map[string]any{"n": len(arr)}, &VisualMeta{Mode: "bars", Badge: "Merge Sort"}, nil, "Initialized array for Merge Sort")
		n := len(arr)
		var msort func(l, r int)
		msort = func(l, r int) {
			if l >= r {
				return
			}
			mid := l + (r-l)/2
			addVis("mark", []int{l, r}, nil, mid, map[string]any{"l": l, "mid": mid, "r": r}, &VisualMeta{Mode: "bars", Range: []int{l, r}, Pointers: []PointerTag{{Index: l, Label: "l"}, {Index: mid, Label: "mid", Color: "pivot"}, {Index: r, Label: "r"}}, Badge: fmt.Sprintf("split [%d..%d]", l, r)}, nil, fmt.Sprintf("Split range [%d..%d] at mid=%d", l, r, mid))
			msort(l, mid)
			msort(mid+1, r)
			left := append([]int(nil), arr[l:mid+1]...)
			right := append([]int(nil), arr[mid+1:r+1]...)
			i, j, k := 0, 0, l
			for i < len(left) && j < len(right) {
				addVis("compare", []int{l + i, mid + 1 + j}, nil, mid, map[string]any{"l": l, "r": r, "k": k}, &VisualMeta{Mode: "bars", Range: []int{l, r}, Pointers: []PointerTag{{Index: l, Label: "l"}, {Index: mid, Label: "mid", Color: "pivot"}, {Index: r, Label: "r"}}, Badge: fmt.Sprintf("merge [%d..%d] + [%d..%d]", l, mid, mid+1, r)}, nil, fmt.Sprintf("Compare left %d vs right %d", left[i], right[j]))
				if left[i] <= right[j] {
					arr[k] = left[i]
					i++
				} else {
					arr[k] = right[j]
					j++
				}
				addVis("set", []int{k}, nil, -1, map[string]any{"k": k, "val": arr[k]}, &VisualMeta{Mode: "bars", Range: []int{l, r}, Pointers: []PointerTag{{Index: k, Label: "k", Color: "swap"}}, Badge: fmt.Sprintf("merge [%d..%d]", l, r)}, nil, fmt.Sprintf("Merge set arr[%d] = %d", k, arr[k]))
				k++
			}
			for i < len(left) {
				arr[k] = left[i]
				addVis("set", []int{k}, nil, -1, map[string]any{"k": k, "val": arr[k]}, &VisualMeta{Mode: "bars", Range: []int{l, r}, Pointers: []PointerTag{{Index: k, Label: "k", Color: "swap"}}, Badge: fmt.Sprintf("copy left [%d..%d]", l, r)}, nil, fmt.Sprintf("Copy left arr[%d] = %d", k, arr[k]))
				i++
				k++
			}
			for j < len(right) {
				arr[k] = right[j]
				addVis("set", []int{k}, nil, -1, map[string]any{"k": k, "val": arr[k]}, &VisualMeta{Mode: "bars", Range: []int{l, r}, Pointers: []PointerTag{{Index: k, Label: "k", Color: "swap"}}, Badge: fmt.Sprintf("copy right [%d..%d]", l, r)}, nil, fmt.Sprintf("Copy right arr[%d] = %d", k, arr[k]))
				j++
				k++
			}
			var doneRange []int
			if l == 0 && r == n-1 {
				doneRange = allIdx(n)
			}
			addVis("sorted", nil, doneRange, -1, map[string]any{"l": l, "r": r}, &VisualMeta{Mode: "bars", Range: []int{l, r}, Badge: fmt.Sprintf("merged [%d..%d]", l, r)}, nil, fmt.Sprintf("Merged range [%d..%d]", l, r))
		}
		msort(0, n-1)
		addVis("done", nil, allIdx(n), -1, nil, &VisualMeta{Mode: "bars", Badge: "Sorted"}, nil, "Merge sort complete")

	case strings.Contains(lowerLesson, "quick") || strings.Contains(lowerCode, "partition("):
		addVis("init", nil, nil, -1, map[string]any{"n": len(arr)}, &VisualMeta{Mode: "bars", Badge: "Quick Sort"}, nil, "Initialized array for Quick Sort")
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
			addVis("mark", []int{hi}, collectSorted(), hi, map[string]any{"low": lo, "high": hi, "pivot": pivot}, &VisualMeta{Mode: "bars", Range: []int{lo, hi}, Pointers: []PointerTag{{Index: lo, Label: "lo"}, {Index: hi, Label: "pivot", Color: "pivot"}}, Badge: fmt.Sprintf("pivot = %d", pivot)}, nil, fmt.Sprintf("Choose pivot arr[%d]=%d", hi, pivot))
			for j := lo; j < hi; j++ {
				ptrs := []PointerTag{{Index: i, Label: "i"}, {Index: j, Label: "j", Color: "compare"}, {Index: hi, Label: "pivot", Color: "pivot"}}
				addVis("compare", []int{j, hi}, collectSorted(), hi, map[string]any{"i": i, "j": j, "pivot": pivot}, &VisualMeta{Mode: "bars", Range: []int{lo, hi}, Pointers: ptrs, Badge: fmt.Sprintf("pivot = %d", pivot)}, nil, fmt.Sprintf("Compare arr[%d]=%d with pivot %d", j, arr[j], pivot))
				if arr[j] < pivot {
					if i != j {
						arr[i], arr[j] = arr[j], arr[i]
						ptrsSwap := []PointerTag{{Index: i, Label: "i", Color: "swap"}, {Index: j, Label: "j", Color: "swap"}, {Index: hi, Label: "pivot", Color: "pivot"}}
						addVis("swap", []int{i, j}, collectSorted(), hi, map[string]any{"i": i, "j": j}, &VisualMeta{Mode: "bars", Range: []int{lo, hi}, Pointers: ptrsSwap, Badge: fmt.Sprintf("pivot = %d", pivot)}, nil, fmt.Sprintf("Swap arr[%d] and arr[%d]", i, j))
					}
					i++
				}
			}
			if i != hi {
				arr[i], arr[hi] = arr[hi], arr[i]
				addVis("swap", []int{i, hi}, collectSorted(), i, map[string]any{"pivot_pos": i}, &VisualMeta{Mode: "bars", Range: []int{lo, hi}, Pointers: []PointerTag{{Index: i, Label: "pivot", Color: "swap"}, {Index: hi, Label: "hi"}}, Badge: fmt.Sprintf("place pivot @ %d", i)}, nil, fmt.Sprintf("Place pivot at index %d", i))
			}
			sortedMap[i] = true
			addVis("sorted", nil, collectSorted(), i, map[string]any{"pivot_pos": i}, &VisualMeta{Mode: "bars", Pointers: []PointerTag{{Index: i, Label: "locked", Color: "sorted"}}, Badge: fmt.Sprintf("pivot %d locked", arr[i])}, nil, fmt.Sprintf("Pivot %d locked at index %d", arr[i], i))
			qsort(lo, i-1)
			qsort(i+1, hi)
		}
		qsort(0, n-1)
		addVis("done", nil, allIdx(n), -1, nil, &VisualMeta{Mode: "bars", Badge: "Sorted"}, nil, "Quick sort complete")

	case strings.Contains(lowerLesson, "heap"):
		n := len(arr)
		addVis("init", nil, nil, -1, map[string]any{"n": n}, &VisualMeta{Mode: "heap", Badge: fmt.Sprintf("Max-Heap (%d nodes)", n)}, buildHeapTree(n, nil), "Initialized Binary Max-Heap for Heap Sort")
		var sorted []int
		var heapify func(size, root int)
		heapify = func(size, root int) {
			largest := root
			left := 2*root + 1
			right := 2*root + 2
			if left < size {
				act := []int{left, largest}
				addVis("compare", act, sorted, root, map[string]any{"size": size, "root": root, "left": left}, &VisualMeta{Mode: "heap", Pointers: []PointerTag{{Index: root, Label: "root", Color: "pivot"}, {Index: left, Label: "L", Color: "compare"}}, Badge: fmt.Sprintf("heapify size = %d", size)}, buildHeapTree(size, act), fmt.Sprintf("Compare left arr[%d]=%d vs arr[%d]=%d", left, arr[left], largest, arr[largest]))
				if arr[left] > arr[largest] {
					largest = left
				}
			}
			if right < size {
				act := []int{right, largest}
				addVis("compare", act, sorted, root, map[string]any{"size": size, "root": root, "right": right}, &VisualMeta{Mode: "heap", Pointers: []PointerTag{{Index: root, Label: "root", Color: "pivot"}, {Index: right, Label: "R", Color: "compare"}}, Badge: fmt.Sprintf("heapify size = %d", size)}, buildHeapTree(size, act), fmt.Sprintf("Compare right arr[%d]=%d vs arr[%d]=%d", right, arr[right], largest, arr[largest]))
				if arr[right] > arr[largest] {
					largest = right
				}
			}
			if largest != root {
				arr[root], arr[largest] = arr[largest], arr[root]
				act := []int{root, largest}
				addVis("swap", act, sorted, largest, map[string]any{"root": root, "largest": largest}, &VisualMeta{Mode: "heap", Pointers: []PointerTag{{Index: root, Label: "root", Color: "swap"}, {Index: largest, Label: "swap", Color: "swap"}}, Badge: fmt.Sprintf("sift down · size = %d", size)}, buildHeapTree(size, act), fmt.Sprintf("Heapify swap arr[%d] <-> arr[%d]", root, largest))
				heapify(size, largest)
			}
		}
		for i := n/2 - 1; i >= 0; i-- {
			heapify(n, i)
		}
		for i := n - 1; i > 0; i-- {
			arr[0], arr[i] = arr[i], arr[0]
			act := []int{0, i}
			addVis("swap", act, sorted, 0, map[string]any{"heap_end": i}, &VisualMeta{Mode: "heap", Pointers: []PointerTag{{Index: 0, Label: "max", Color: "swap"}, {Index: i, Label: "end", Color: "swap"}}, Badge: fmt.Sprintf("extract max %d -> [%d]", arr[i], i)}, buildHeapTree(i+1, act), fmt.Sprintf("Extract max %d to arr[%d]", arr[i], i))
			sorted = append(sorted, i)
			addVis("sorted", nil, sorted, -1, map[string]any{"fixed": i}, &VisualMeta{Mode: "heap", Pointers: []PointerTag{{Index: i, Label: "done", Color: "sorted"}}, Badge: fmt.Sprintf("heap size = %d", i)}, buildHeapTree(i, nil), fmt.Sprintf("Index %d finalized (%d)", i, arr[i]))
			heapify(i, 0)
		}
		addVis("done", nil, allIdx(n), -1, nil, &VisualMeta{Mode: "heap", Badge: "Heap Sort Complete"}, buildHeapTree(0, nil), "Heap sort complete")

	case strings.Contains(lowerLesson, "counting"):
		addVis("init", nil, nil, -1, map[string]any{"n": len(arr)}, &VisualMeta{Mode: "bars", Badge: "Counting Sort"}, nil, "Initialized array for Counting Sort")
		n := len(arr)
		minV, maxV := arr[0], arr[0]
		for i, v := range arr {
			addVis("compare", []int{i}, nil, i, map[string]any{"i": i, "min": minV, "max": maxV}, &VisualMeta{Mode: "bars", Pointers: []PointerTag{{Index: i, Label: "scan", Color: "compare"}}, Badge: fmt.Sprintf("range [%d..%d]", minV, maxV)}, nil, fmt.Sprintf("Scan range: arr[%d]=%d", i, v))
			if v < minV {
				minV = v
			}
			if v > maxV {
				maxV = v
			}
		}
		buildCountBuckets := func(cnt []int, activeVal int) []BucketItem {
			var out []BucketItem
			showAll := maxV-minV <= 12
			for off, c := range cnt {
				val := off + minV
				if !showAll && c == 0 && val != activeVal {
					continue
				}
				if len(out) >= 14 && val != activeVal {
					continue
				}
				out = append(out, BucketItem{
					Label:  fmt.Sprintf("%d", val),
					Count:  c,
					Active: val == activeVal,
				})
			}
			return out
		}
		if maxV-minV <= 512 {
			cnt := make([]int, maxV-minV+1)
			for i, v := range arr {
				cnt[v-minV]++
				addVis("mark", []int{i}, nil, i, map[string]any{"val": v, "count": cnt[v-minV]}, &VisualMeta{Mode: "bars", Pointers: []PointerTag{{Index: i, Label: "cnt", Color: "pivot"}}, Buckets: buildCountBuckets(cnt, v), Badge: fmt.Sprintf("count[%d] = %d", v, cnt[v-minV])}, nil, fmt.Sprintf("Count[%d] = %d", v, cnt[v-minV]))
			}
			idx := 0
			var sorted []int
			for offset, c := range cnt {
				val := offset + minV
				for k := 0; k < c; k++ {
					arr[idx] = val
					sorted = append(sorted, idx)
					addVis("set", []int{idx}, sorted, -1, map[string]any{"idx": idx, "val": val}, &VisualMeta{Mode: "bars", Pointers: []PointerTag{{Index: idx, Label: "out", Color: "swap"}}, Buckets: buildCountBuckets(cnt, val), Badge: fmt.Sprintf("emit %d -> [%d]", val, idx)}, nil, fmt.Sprintf("Write arr[%d] = %d", idx, val))
					idx++
				}
			}
		}
		addVis("done", nil, allIdx(n), -1, nil, &VisualMeta{Mode: "bars", Badge: "Counting Sort Complete"}, nil, "Counting sort complete")

	case strings.Contains(lowerLesson, "radix"):
		addVis("init", nil, nil, -1, map[string]any{"n": len(arr)}, &VisualMeta{Mode: "bars", Badge: "LSD Radix Sort"}, nil, "Initialized array for LSD Radix Sort")
		n := len(arr)
		maxV := 0
		for _, v := range arr {
			if v > maxV {
				maxV = v
			}
		}
		makeRadixBuckets := func(b [10][]int, activeDigit int) []BucketItem {
			out := make([]BucketItem, 10)
			for d := 0; d < 10; d++ {
				out[d] = BucketItem{
					Label:  fmt.Sprintf("%d", d),
					Values: append([]int(nil), b[d]...),
					Count:  len(b[d]),
					Active: d == activeDigit,
				}
			}
			return out
		}
		for exp := 1; maxV/exp > 0; exp *= 10 {
			var buckets [10][]int
			addVis("mark", nil, nil, -1, map[string]any{"exp": exp}, &VisualMeta{Mode: "bars", Buckets: makeRadixBuckets(buckets, -1), Badge: fmt.Sprintf("exp = %d", exp)}, nil, fmt.Sprintf("Bucket pass for digit place %d", exp))
			for i, v := range arr {
				d := (v / exp) % 10
				if d < 0 {
					d = 0
				}
				buckets[d] = append(buckets[d], v)
				addVis("compare", []int{i}, nil, i, map[string]any{"exp": exp, "val": v, "digit": d}, &VisualMeta{Mode: "bars", Pointers: []PointerTag{{Index: i, Label: fmt.Sprintf("d=%d", d), Color: "compare"}}, Buckets: makeRadixBuckets(buckets, d), Badge: fmt.Sprintf("exp = %d · bucket[%d]", exp, d)}, nil, fmt.Sprintf("arr[%d]=%d -> bucket[%d]", i, v, d))
			}
			idx := 0
			for d := 0; d < 10; d++ {
				for _, v := range buckets[d] {
					arr[idx] = v
					addVis("set", []int{idx}, nil, -1, map[string]any{"exp": exp, "idx": idx, "val": v}, &VisualMeta{Mode: "bars", Pointers: []PointerTag{{Index: idx, Label: "out", Color: "swap"}}, Buckets: makeRadixBuckets(buckets, d), Badge: fmt.Sprintf("collect bucket[%d]", d)}, nil, fmt.Sprintf("Collect bucket[%d] -> arr[%d]=%d", d, idx, v))
					idx++
				}
			}
		}
		addVis("done", nil, allIdx(n), -1, nil, &VisualMeta{Mode: "bars", Badge: "Radix Sort Complete"}, nil, "Radix sort complete")

	case strings.Contains(lowerLesson, "cocktail"):
		addVis("init", nil, nil, -1, map[string]any{"n": len(arr)}, &VisualMeta{Mode: "bars", Badge: "Cocktail Shaker Sort"}, nil, "Initialized array for Cocktail Shaker Sort")
		n := len(arr)
		left, right := 0, n-1
		swapped := true
		sortedMap := make([]bool, n)
		collectSorted := func() []int {
			var s []int
			for i, ok := range sortedMap {
				if ok {
					s = append(s, i)
				}
			}
			return s
		}
		for swapped && left < right {
			swapped = false
			for i := left; i < right; i++ {
				ptrs := []PointerTag{{Index: left, Label: "L"}, {Index: i, Label: "i", Color: "compare"}, {Index: right, Label: "R"}}
				addVis("compare", []int{i, i + 1}, collectSorted(), -1, map[string]any{"dir": "fwd", "i": i}, &VisualMeta{Mode: "bars", Range: []int{left, right}, Pointers: ptrs, Badge: "pass ->"}, nil, fmt.Sprintf("Forward compare arr[%d]=%d vs arr[%d]=%d", i, arr[i], i+1, arr[i+1]))
				if arr[i] > arr[i+1] {
					arr[i], arr[i+1] = arr[i+1], arr[i]
					swapped = true
					addVis("swap", []int{i, i + 1}, collectSorted(), -1, map[string]any{"dir": "fwd", "i": i}, &VisualMeta{Mode: "bars", Range: []int{left, right}, Pointers: []PointerTag{{Index: i, Label: "swap", Color: "swap"}, {Index: i + 1, Label: "swap", Color: "swap"}}, Badge: "pass ->"}, nil, fmt.Sprintf("Forward swap arr[%d] <-> arr[%d]", i, i+1))
				}
			}
			sortedMap[right] = true
			addVis("sorted", nil, collectSorted(), -1, map[string]any{"right": right}, &VisualMeta{Mode: "bars", Range: []int{left, right}, Pointers: []PointerTag{{Index: right, Label: "R", Color: "sorted"}}}, nil, fmt.Sprintf("Right bound %d sorted", right))
			right--
			if !swapped {
				break
			}
			swapped = false
			for i := right; i > left; i-- {
				ptrs := []PointerTag{{Index: left, Label: "L"}, {Index: i, Label: "i", Color: "compare"}, {Index: right, Label: "R"}}
				addVis("compare", []int{i - 1, i}, collectSorted(), -1, map[string]any{"dir": "bwd", "i": i}, &VisualMeta{Mode: "bars", Range: []int{left, right}, Pointers: ptrs, Badge: "<- pass"}, nil, fmt.Sprintf("Backward compare arr[%d]=%d vs arr[%d]=%d", i-1, arr[i-1], i, arr[i]))
				if arr[i-1] > arr[i] {
					arr[i-1], arr[i] = arr[i], arr[i-1]
					swapped = true
					addVis("swap", []int{i - 1, i}, collectSorted(), -1, map[string]any{"dir": "bwd", "i": i}, &VisualMeta{Mode: "bars", Range: []int{left, right}, Pointers: []PointerTag{{Index: i - 1, Label: "swap", Color: "swap"}, {Index: i, Label: "swap", Color: "swap"}}, Badge: "<- pass"}, nil, fmt.Sprintf("Backward swap arr[%d] <-> arr[%d]", i-1, i))
				}
			}
			sortedMap[left] = true
			addVis("sorted", nil, collectSorted(), -1, map[string]any{"left": left}, &VisualMeta{Mode: "bars", Range: []int{left, right}, Pointers: []PointerTag{{Index: left, Label: "L", Color: "sorted"}}}, nil, fmt.Sprintf("Left bound %d sorted", left))
			left++
		}
		addVis("done", nil, allIdx(n), -1, nil, &VisualMeta{Mode: "bars", Badge: "Sorted"}, nil, "Cocktail Shaker sort complete")

	// --- Unit 02: Searching & Binary Search (5) ---
	case strings.Contains(lowerLesson, "linear_search"):
		n := len(arr)
		target := arr[n/2]
		if n > 2 {
			target = arr[n-2]
		}
		addVis("init", nil, nil, -1, map[string]any{"n": n, "target": target}, &VisualMeta{Mode: "bars", Badge: fmt.Sprintf("target = %d", target)}, nil, fmt.Sprintf("Linear search for target=%d", target))
		found := -1
		for i := 0; i < n; i++ {
			addVis("compare", []int{i}, nil, i, map[string]any{"i": i, "val": arr[i], "target": target}, &VisualMeta{Mode: "bars", Pointers: []PointerTag{{Index: i, Label: "i", Color: "compare"}}, Badge: fmt.Sprintf("target = %d", target)}, nil, fmt.Sprintf("Check arr[%d]=%d == %d", i, arr[i], target))
			if arr[i] == target {
				found = i
				addVis("sorted", nil, []int{i}, i, map[string]any{"found": i, "target": target}, &VisualMeta{Mode: "bars", Pointers: []PointerTag{{Index: i, Label: "found", Color: "sorted"}}, Badge: fmt.Sprintf("found @ %d", i)}, nil, fmt.Sprintf("Found target %d at index %d", target, i))
				break
			}
		}
		var fin []int
		if found >= 0 {
			fin = []int{found}
		}
		addVis("done", nil, fin, found, map[string]any{"result": found}, &VisualMeta{Mode: "bars", Badge: fmt.Sprintf("result = %d", found)}, nil, fmt.Sprintf("Linear search returned index %d", found))

	case strings.Contains(lowerLesson, "binary_search"):
		sortIntsAsc(arr)
		n := len(arr)
		target := arr[(n*2)/3]
		addVis("init", nil, nil, -1, map[string]any{"n": n, "target": target}, &VisualMeta{Mode: "bars", Range: []int{0, n - 1}, Badge: fmt.Sprintf("target = %d", target)}, nil, fmt.Sprintf("Sorted array; binary search for target=%d", target))
		lo, hi, found := 0, n-1, -1
		for lo <= hi {
			mid := lo + (hi-lo)/2
			ptrs := []PointerTag{{Index: lo, Label: "lo"}, {Index: mid, Label: "mid", Color: "compare"}, {Index: hi, Label: "hi"}}
			addVis("compare", []int{lo, mid, hi}, nil, mid, map[string]any{"low": lo, "mid": mid, "high": hi, "target": target}, &VisualMeta{Mode: "bars", Range: []int{lo, hi}, Pointers: ptrs, Badge: fmt.Sprintf("target = %d", target)}, nil, fmt.Sprintf("Check mid=%d (arr[mid]=%d) vs target=%d", mid, arr[mid], target))
			if arr[mid] == target {
				found = mid
				addVis("sorted", nil, []int{mid}, mid, map[string]any{"found": mid}, &VisualMeta{Mode: "bars", Pointers: []PointerTag{{Index: mid, Label: "found", Color: "sorted"}}, Badge: fmt.Sprintf("found @ %d", mid)}, nil, fmt.Sprintf("Found target %d at index %d", target, mid))
				break
			} else if arr[mid] < target {
				lo = mid + 1
				rngHi := hi
				if lo > rngHi {
					rngHi = lo
				}
				addVis("mark", []int{mid}, nil, mid, map[string]any{"low": lo, "high": hi}, &VisualMeta{Mode: "bars", Range: []int{lo, rngHi}, Pointers: []PointerTag{{Index: lo, Label: "lo", Color: "pivot"}, {Index: hi, Label: "hi"}}, Badge: fmt.Sprintf("go right -> [%d..%d]", lo, hi)}, nil, fmt.Sprintf("arr[mid] < target -> low = %d", lo))
			} else {
				hi = mid - 1
				rngLo := lo
				if hi < rngLo {
					rngLo = hi
				}
				addVis("mark", []int{mid}, nil, mid, map[string]any{"low": lo, "high": hi}, &VisualMeta{Mode: "bars", Range: []int{rngLo, hi}, Pointers: []PointerTag{{Index: lo, Label: "lo"}, {Index: hi, Label: "hi", Color: "pivot"}}, Badge: fmt.Sprintf("go left -> [%d..%d]", lo, hi)}, nil, fmt.Sprintf("arr[mid] > target -> high = %d", hi))
			}
		}
		var fin []int
		if found >= 0 {
			fin = []int{found}
		}
		addVis("done", nil, fin, found, map[string]any{"result": found}, &VisualMeta{Mode: "bars", Badge: fmt.Sprintf("index = %d", found)}, nil, fmt.Sprintf("Binary search index = %d", found))

	case strings.Contains(lowerLesson, "lower_bound"):
		sortIntsAsc(arr)
		n := len(arr)
		target := arr[n/2]
		addVis("init", nil, nil, -1, map[string]any{"n": n, "target": target}, &VisualMeta{Mode: "bars", Range: []int{0, n - 1}, Badge: fmt.Sprintf("lower_bound >= %d", target)}, nil, fmt.Sprintf("Lower bound (first >= %d)", target))
		lo, hi := 0, n
		for lo < hi {
			mid := lo + (hi-lo)/2
			hiClamp := hi
			if hiClamp >= n {
				hiClamp = n - 1
			}
			ptrs := []PointerTag{{Index: lo, Label: "lo"}, {Index: mid, Label: "mid", Color: "compare"}, {Index: hiClamp, Label: fmt.Sprintf("hi(%d)", hi)}}
			addVis("compare", []int{mid}, nil, mid, map[string]any{"low": lo, "mid": mid, "high": hi, "target": target}, &VisualMeta{Mode: "bars", Range: []int{lo, hiClamp}, Pointers: ptrs, Badge: fmt.Sprintf(">= %d", target)}, nil, fmt.Sprintf("Compare arr[%d]=%d >= %d", mid, arr[mid], target))
			if arr[mid] >= target {
				hi = mid
				hiClamp = hi
				if hiClamp >= n {
					hiClamp = n - 1
				}
				addVis("mark", []int{mid}, nil, mid, map[string]any{"low": lo, "high": hi}, &VisualMeta{Mode: "bars", Range: []int{lo, hiClamp}, Pointers: []PointerTag{{Index: lo, Label: "lo"}, {Index: hiClamp, Label: fmt.Sprintf("hi(%d)", hi), Color: "pivot"}}, Badge: fmt.Sprintf(">= %d", target)}, nil, fmt.Sprintf("Candidate found -> high = %d", hi))
			} else {
				lo = mid + 1
				loClamp := lo
				if loClamp >= n {
					loClamp = n - 1
				}
				addVis("mark", []int{mid}, nil, mid, map[string]any{"low": lo, "high": hi}, &VisualMeta{Mode: "bars", Range: []int{loClamp, hiClamp}, Pointers: []PointerTag{{Index: loClamp, Label: fmt.Sprintf("lo(%d)", lo), Color: "pivot"}, {Index: hiClamp, Label: fmt.Sprintf("hi(%d)", hi)}}, Badge: fmt.Sprintf(">= %d", target)}, nil, fmt.Sprintf("Too small -> low = %d", lo))
			}
		}
		var fin []int
		if lo < n {
			fin = []int{lo}
		}
		addVis("done", nil, fin, lo, map[string]any{"lower_bound": lo}, &VisualMeta{Mode: "bars", Pointers: []PointerTag{{Index: minInt(lo, n-1), Label: "ans", Color: "sorted"}}, Badge: fmt.Sprintf("lower_bound = %d", lo)}, nil, fmt.Sprintf("Lower bound index = %d", lo))

	case strings.Contains(lowerLesson, "upper_bound"):
		sortIntsAsc(arr)
		n := len(arr)
		target := arr[n/2]
		addVis("init", nil, nil, -1, map[string]any{"n": n, "target": target}, &VisualMeta{Mode: "bars", Range: []int{0, n - 1}, Badge: fmt.Sprintf("upper_bound > %d", target)}, nil, fmt.Sprintf("Upper bound (first > %d)", target))
		lo, hi := 0, n
		for lo < hi {
			mid := lo + (hi-lo)/2
			hiClamp := minInt(hi, n-1)
			ptrs := []PointerTag{{Index: lo, Label: "lo"}, {Index: mid, Label: "mid", Color: "compare"}, {Index: hiClamp, Label: fmt.Sprintf("hi(%d)", hi)}}
			addVis("compare", []int{mid}, nil, mid, map[string]any{"low": lo, "mid": mid, "high": hi, "target": target}, &VisualMeta{Mode: "bars", Range: []int{lo, hiClamp}, Pointers: ptrs, Badge: fmt.Sprintf("> %d", target)}, nil, fmt.Sprintf("Compare arr[%d]=%d > %d", mid, arr[mid], target))
			if arr[mid] > target {
				hi = mid
				addVis("mark", []int{mid}, nil, mid, map[string]any{"low": lo, "high": hi}, &VisualMeta{Mode: "bars", Range: []int{lo, minInt(hi, n-1)}, Pointers: []PointerTag{{Index: lo, Label: "lo"}, {Index: minInt(hi, n-1), Label: fmt.Sprintf("hi(%d)", hi), Color: "pivot"}}, Badge: fmt.Sprintf("> %d", target)}, nil, fmt.Sprintf("Greater -> high = %d", hi))
			} else {
				lo = mid + 1
				addVis("mark", []int{mid}, nil, mid, map[string]any{"low": lo, "high": hi}, &VisualMeta{Mode: "bars", Range: []int{minInt(lo, n-1), hiClamp}, Pointers: []PointerTag{{Index: minInt(lo, n-1), Label: fmt.Sprintf("lo(%d)", lo), Color: "pivot"}, {Index: hiClamp, Label: fmt.Sprintf("hi(%d)", hi)}}, Badge: fmt.Sprintf("> %d", target)}, nil, fmt.Sprintf("<= target -> low = %d", lo))
			}
		}
		var fin []int
		if lo < n {
			fin = []int{lo}
		}
		addVis("done", nil, fin, lo, map[string]any{"upper_bound": lo}, &VisualMeta{Mode: "bars", Pointers: []PointerTag{{Index: minInt(lo, n-1), Label: "ans", Color: "sorted"}}, Badge: fmt.Sprintf("upper_bound = %d", lo)}, nil, fmt.Sprintf("Upper bound index = %d", lo))

	case strings.Contains(lowerLesson, "peak_finding"):
		n := len(arr)
		addVis("init", nil, nil, -1, map[string]any{"n": n}, &VisualMeta{Mode: "bars", Range: []int{0, n - 1}, Badge: "Peak Finding"}, nil, "Find Peak Element via Binary Search")
		lo, hi := 0, n-1
		for lo < hi {
			mid := lo + (hi-lo)/2
			ptrs := []PointerTag{{Index: lo, Label: "lo"}, {Index: mid, Label: "mid", Color: "compare"}, {Index: hi, Label: "hi"}}
			addVis("compare", []int{mid, mid + 1}, nil, mid, map[string]any{"low": lo, "mid": mid, "high": hi}, &VisualMeta{Mode: "bars", Range: []int{lo, hi}, Pointers: ptrs, Badge: "slope compare"}, nil, fmt.Sprintf("Compare slope arr[%d]=%d vs arr[%d]=%d", mid, arr[mid], mid+1, arr[mid+1]))
			if arr[mid] < arr[mid+1] {
				lo = mid + 1
				addVis("mark", []int{lo}, nil, lo, map[string]any{"low": lo, "high": hi}, &VisualMeta{Mode: "bars", Range: []int{lo, hi}, Pointers: []PointerTag{{Index: lo, Label: "lo", Color: "pivot"}, {Index: hi, Label: "hi"}}, Badge: "rising -> right"}, nil, fmt.Sprintf("Rising slope -> move right low = %d", lo))
			} else {
				hi = mid
				addVis("mark", []int{hi}, nil, hi, map[string]any{"low": lo, "high": hi}, &VisualMeta{Mode: "bars", Range: []int{lo, hi}, Pointers: []PointerTag{{Index: lo, Label: "lo"}, {Index: hi, Label: "hi", Color: "pivot"}}, Badge: "falling -> left"}, nil, fmt.Sprintf("Falling/Peak -> move left high = %d", hi))
			}
		}
		addVis("done", nil, []int{lo}, lo, map[string]any{"peak_index": lo, "peak_val": arr[lo]}, &VisualMeta{Mode: "bars", Pointers: []PointerTag{{Index: lo, Label: "peak", Color: "sorted"}}, Badge: fmt.Sprintf("peak = %d @ %d", arr[lo], lo)}, nil, fmt.Sprintf("Peak found at index %d (%d)", lo, arr[lo]))

	// --- Unit 03: Two Pointers & Sliding Window (5) ---
	case strings.Contains(lowerLesson, "reverse_array"):
		n := len(arr)
		addVis("init", nil, nil, -1, map[string]any{"n": n}, &VisualMeta{Mode: "bars", Pointers: []PointerTag{{Index: 0, Label: "L"}, {Index: n - 1, Label: "R"}}, Badge: "Two-Pointer Reverse"}, nil, "Two-Pointer In-Place Array Reverse")
		l, r := 0, n-1
		var sorted []int
		for l < r {
			addVis("compare", []int{l, r}, sorted, -1, map[string]any{"left": l, "right": r}, &VisualMeta{Mode: "bars", Pointers: []PointerTag{{Index: l, Label: "L", Color: "compare"}, {Index: r, Label: "R", Color: "compare"}}, Badge: fmt.Sprintf("pair (%d, %d)", l, r)}, nil, fmt.Sprintf("Select pair arr[%d]=%d and arr[%d]=%d", l, arr[l], r, arr[r]))
			arr[l], arr[r] = arr[r], arr[l]
			sorted = append(sorted, l, r)
			addVis("swap", []int{l, r}, sorted, -1, map[string]any{"left": l, "right": r}, &VisualMeta{Mode: "bars", Pointers: []PointerTag{{Index: l, Label: "L", Color: "swap"}, {Index: r, Label: "R", Color: "swap"}}, Badge: fmt.Sprintf("swap %d <-> %d", l, r)}, nil, fmt.Sprintf("Swap arr[%d] <-> arr[%d]", l, r))
			l++
			r--
		}
		addVis("done", nil, allIdx(n), -1, nil, &VisualMeta{Mode: "bars", Badge: "Reversed"}, nil, "Array reverse complete")

	case strings.Contains(lowerLesson, "two_sum"):
		sortIntsAsc(arr)
		n := len(arr)
		target := arr[0] + arr[n-1]
		if n >= 4 {
			target = arr[1] + arr[n-2]
		}
		addVis("init", nil, nil, -1, map[string]any{"n": n, "target": target}, &VisualMeta{Mode: "bars", Pointers: []PointerTag{{Index: 0, Label: "L"}, {Index: n - 1, Label: "R"}}, Badge: fmt.Sprintf("target = %d", target)}, nil, fmt.Sprintf("Two Sum on Sorted Array (target=%d)", target))
		l, r := 0, n-1
		var ans []int
		for l < r {
			sum := arr[l] + arr[r]
			addVis("compare", []int{l, r}, nil, -1, map[string]any{"left": l, "right": r, "sum": sum, "target": target}, &VisualMeta{Mode: "bars", Range: []int{l, r}, Pointers: []PointerTag{{Index: l, Label: "L", Color: "compare"}, {Index: r, Label: "R", Color: "compare"}}, Badge: fmt.Sprintf("%d + %d = %d (target %d)", arr[l], arr[r], sum, target)}, nil, fmt.Sprintf("arr[%d]+arr[%d] = %d vs %d", l, r, sum, target))
			if sum == target {
				ans = []int{l, r}
				addVis("sorted", nil, ans, -1, map[string]any{"left": l, "right": r, "sum": sum}, &VisualMeta{Mode: "bars", Pointers: []PointerTag{{Index: l, Label: "L", Color: "sorted"}, {Index: r, Label: "R", Color: "sorted"}}, Badge: fmt.Sprintf("matched %d + %d = %d", arr[l], arr[r], target)}, nil, fmt.Sprintf("Matched pair (%d, %d)", l, r))
				break
			} else if sum < target {
				l++
				addVis("mark", []int{l}, nil, l, map[string]any{"left": l, "right": r}, &VisualMeta{Mode: "bars", Range: []int{l, r}, Pointers: []PointerTag{{Index: l, Label: "L", Color: "pivot"}, {Index: r, Label: "R"}}, Badge: fmt.Sprintf("sum < %d -> L++", target)}, nil, fmt.Sprintf("Sum too small -> left = %d", l))
			} else {
				r--
				addVis("mark", []int{r}, nil, r, map[string]any{"left": l, "right": r}, &VisualMeta{Mode: "bars", Range: []int{l, r}, Pointers: []PointerTag{{Index: l, Label: "L"}, {Index: r, Label: "R", Color: "pivot"}}, Badge: fmt.Sprintf("sum > %d -> R--", target)}, nil, fmt.Sprintf("Sum too large -> right = %d", r))
			}
		}
		addVis("done", nil, ans, -1, map[string]any{"pair": ans}, &VisualMeta{Mode: "bars", Badge: fmt.Sprintf("target = %d", target)}, nil, "Two Sum Sorted complete")

	case strings.Contains(lowerLesson, "dutch_national_flag"):
		n := len(arr)
		pivotVal := 1
		hasOnly012 := true
		for _, v := range arr {
			if v < 0 || v > 2 {
				hasOnly012 = false
				break
			}
		}
		if !hasOnly012 && n > 0 {
			cp := append([]int(nil), arr...)
			sortIntsAsc(cp)
			pivotVal = cp[n/2]
		}
		addVis("init", nil, nil, -1, map[string]any{"n": n, "pivot_val": pivotVal}, &VisualMeta{Mode: "bars", Badge: fmt.Sprintf("midVal = %d", pivotVal)}, nil, fmt.Sprintf("Dutch National Flag 3-Way Partition (mid=%d)", pivotVal))
		lo, mid, hi := 0, 0, n-1
		for mid <= hi {
			ptrs := []PointerTag{{Index: lo, Label: "lo"}, {Index: mid, Label: "mid", Color: "compare"}, {Index: hi, Label: "hi"}}
			addVis("compare", []int{mid}, nil, mid, map[string]any{"low": lo, "mid": mid, "high": hi, "val": arr[mid]}, &VisualMeta{Mode: "bars", Range: []int{lo, hi}, Pointers: ptrs, Badge: fmt.Sprintf("midVal = %d", pivotVal)}, nil, fmt.Sprintf("Inspect arr[%d]=%d", mid, arr[mid]))
			if arr[mid] < pivotVal {
				if lo != mid {
					arr[lo], arr[mid] = arr[mid], arr[lo]
					addVis("swap", []int{lo, mid}, nil, lo, map[string]any{"low": lo, "mid": mid}, &VisualMeta{Mode: "bars", Range: []int{lo, hi}, Pointers: []PointerTag{{Index: lo, Label: "lo", Color: "swap"}, {Index: mid, Label: "mid", Color: "swap"}, {Index: hi, Label: "hi"}}, Badge: fmt.Sprintf("< %d -> left", pivotVal)}, nil, fmt.Sprintf("Swap < mid: arr[%d] <-> arr[%d]", lo, mid))
				}
				lo++
				mid++
			} else if arr[mid] == pivotVal {
				addVis("mark", []int{mid}, nil, mid, map[string]any{"low": lo, "mid": mid, "high": hi}, &VisualMeta{Mode: "bars", Range: []int{lo, hi}, Pointers: []PointerTag{{Index: lo, Label: "lo"}, {Index: mid, Label: "mid", Color: "pivot"}, {Index: hi, Label: "hi"}}, Badge: fmt.Sprintf("== %d -> keep", pivotVal)}, nil, fmt.Sprintf("Equal to %d -> keep at %d", pivotVal, mid))
				mid++
			} else {
				if mid != hi {
					arr[mid], arr[hi] = arr[hi], arr[mid]
					addVis("swap", []int{mid, hi}, nil, hi, map[string]any{"mid": mid, "high": hi}, &VisualMeta{Mode: "bars", Range: []int{lo, hi}, Pointers: []PointerTag{{Index: lo, Label: "lo"}, {Index: mid, Label: "mid", Color: "swap"}, {Index: hi, Label: "hi", Color: "swap"}}, Badge: fmt.Sprintf("> %d -> right", pivotVal)}, nil, fmt.Sprintf("Swap > mid: arr[%d] <-> arr[%d]", mid, hi))
				}
				hi--
			}
		}
		addVis("done", nil, allIdx(n), -1, map[string]any{"low": lo, "high": hi}, &VisualMeta{Mode: "bars", Badge: "3-Way Partitioned"}, nil, "3-Way Partition complete")

	case strings.Contains(lowerLesson, "sliding_window"):
		n := len(arr)
		k := 3
		if n < k {
			k = n
		}
		addVis("init", nil, nil, -1, map[string]any{"n": n, "k": k}, &VisualMeta{Mode: "bars", Badge: fmt.Sprintf("window k = %d", k)}, nil, fmt.Sprintf("Fixed Sliding Window Max Sum (k=%d)", k))
		winSum, bestSum, bestStart := 0, 0, 0
		for i := 0; i < k; i++ {
			winSum += arr[i]
			addVis("mark", []int{i}, nil, i, map[string]any{"i": i, "win_sum": winSum}, &VisualMeta{Mode: "bars", Range: []int{0, i}, Pointers: []PointerTag{{Index: 0, Label: "L"}, {Index: i, Label: "R", Color: "pivot"}}, Badge: fmt.Sprintf("win = %d", winSum)}, nil, fmt.Sprintf("Accumulate initial window arr[%d]=%d -> sum=%d", i, arr[i], winSum))
		}
		bestSum = winSum
		for i := k; i < n; i++ {
			winSum += arr[i] - arr[i-k]
			var winIdx []int
			for w := i - k + 1; w <= i; w++ {
				winIdx = append(winIdx, w)
			}
			winL, winR := i-k+1, i
			bestR := minInt(bestStart+k-1, n-1)
			addVis("compare", winIdx, nil, i, map[string]any{"start": winL, "end": winR, "win_sum": winSum, "best": bestSum}, &VisualMeta{Mode: "bars", Range: []int{winL, winR}, BestRange: []int{bestStart, bestR}, Pointers: []PointerTag{{Index: winL, Label: "L"}, {Index: winR, Label: "R", Color: "compare"}}, Badge: fmt.Sprintf("win=%d · best=%d", winSum, bestSum)}, nil, fmt.Sprintf("Slide [%d..%d] sum=%d (best=%d)", winL, winR, winSum, bestSum))
			if winSum > bestSum {
				bestSum = winSum
				bestStart = winL
				bestR = minInt(bestStart+k-1, n-1)
				addVis("mark", winIdx, nil, bestStart, map[string]any{"best_start": bestStart, "best_sum": bestSum}, &VisualMeta{Mode: "bars", Range: []int{winL, winR}, BestRange: []int{bestStart, bestR}, Pointers: []PointerTag{{Index: winL, Label: "bestL", Color: "pivot"}, {Index: winR, Label: "bestR", Color: "pivot"}}, Badge: fmt.Sprintf("new best = %d", bestSum)}, nil, fmt.Sprintf("New max window sum = %d at [%d..%d]", bestSum, bestStart, bestR))
			}
		}
		var bestRange []int
		for w := bestStart; w < bestStart+k && w < n; w++ {
			bestRange = append(bestRange, w)
		}
		addVis("done", nil, bestRange, bestStart, map[string]any{"max_sum": bestSum}, &VisualMeta{Mode: "bars", BestRange: []int{bestStart, minInt(bestStart+k-1, n-1)}, Badge: fmt.Sprintf("max sum = %d", bestSum)}, nil, fmt.Sprintf("Max window sum = %d", bestSum))

	case strings.Contains(lowerLesson, "remove_duplicates"):
		sortIntsAsc(arr)
		n := len(arr)
		addVis("init", nil, []int{0}, 0, map[string]any{"n": n}, &VisualMeta{Mode: "bars", Range: []int{0, 0}, Pointers: []PointerTag{{Index: 0, Label: "slow", Color: "sorted"}}, Badge: "unique = 1"}, nil, "Remove Duplicates from Sorted Array")
		slow := 0
		sorted := []int{0}
		for fast := 1; fast < n; fast++ {
			addVis("compare", []int{slow, fast}, sorted, slow, map[string]any{"slow": slow, "fast": fast}, &VisualMeta{Mode: "bars", Range: []int{0, slow}, Pointers: []PointerTag{{Index: slow, Label: "slow", Color: "pivot"}, {Index: fast, Label: "fast", Color: "compare"}}, Badge: fmt.Sprintf("unique = %d", slow+1)}, nil, fmt.Sprintf("Compare unique arr[%d]=%d vs arr[%d]=%d", slow, arr[slow], fast, arr[fast]))
			if arr[fast] != arr[slow] {
				slow++
				arr[slow] = arr[fast]
				sorted = append(sorted, slow)
				addVis("set", []int{slow}, sorted, slow, map[string]any{"slow": slow, "val": arr[slow]}, &VisualMeta{Mode: "bars", Range: []int{0, slow}, Pointers: []PointerTag{{Index: slow, Label: "slow", Color: "swap"}, {Index: fast, Label: "fast"}}, Badge: fmt.Sprintf("unique = %d", slow+1)}, nil, fmt.Sprintf("Keep unique arr[%d] = %d", slow, arr[slow]))
			}
		}
		addVis("done", nil, sorted, -1, map[string]any{"unique_len": slow + 1}, &VisualMeta{Mode: "bars", Range: []int{0, slow}, Badge: fmt.Sprintf("unique length = %d", slow+1)}, nil, fmt.Sprintf("Unique length = %d", slow+1))

	// --- Unit 04: Prefix Sum, Difference Array & Greedy (5) ---
	case strings.Contains(lowerLesson, "prefix_sum"):
		n := len(arr)
		orig := append([]int(nil), arr...)
		addVis("init", nil, []int{0}, 0, map[string]any{"n": n}, &VisualMeta{Mode: "bars", AuxLabel: "orig", AuxArray: orig, Pointers: []PointerTag{{Index: 0, Label: "p0", Color: "sorted"}}, Badge: "Prefix Sum"}, nil, "Build In-Place Prefix Sum Array")
		sorted := []int{0}
		for i := 1; i < n; i++ {
			addVis("compare", []int{i - 1, i}, sorted, i-1, map[string]any{"i": i, "prev": arr[i-1], "cur": arr[i]}, &VisualMeta{Mode: "bars", AuxLabel: "orig", AuxArray: orig, Pointers: []PointerTag{{Index: i - 1, Label: "prev", Color: "pivot"}, {Index: i, Label: "i", Color: "compare"}}, Badge: fmt.Sprintf("%d + %d", arr[i-1], arr[i])}, nil, fmt.Sprintf("pref[%d] = %d + %d", i, arr[i-1], arr[i]))
			arr[i] += arr[i-1]
			sorted = append(sorted, i)
			addVis("set", []int{i}, sorted, i, map[string]any{"i": i, "prefix_sum": arr[i]}, &VisualMeta{Mode: "bars", AuxLabel: "orig", AuxArray: orig, Pointers: []PointerTag{{Index: i, Label: "pref", Color: "swap"}}, Badge: fmt.Sprintf("pref[%d] = %d", i, arr[i])}, nil, fmt.Sprintf("Set pref[%d] = %d", i, arr[i]))
		}
		addVis("done", nil, allIdx(n), -1, nil, &VisualMeta{Mode: "bars", AuxLabel: "orig", AuxArray: orig, Badge: "Prefix Sums Ready"}, nil, fmt.Sprintf("Prefix sums: %v", arr))

	case strings.Contains(lowerLesson, "difference_array"):
		n := len(arr)
		orig := append([]int(nil), arr...)
		addVis("init", nil, nil, -1, map[string]any{"n": n}, &VisualMeta{Mode: "bars", Signed: true, AuxLabel: "orig", AuxArray: orig, Range: []int{1, maxInt(1, n-2)}, Badge: "+10 on [1..n-2]"}, nil, "Difference Array Range Add (+10 on [1..n-2])")
		diff := make([]int, n)
		diff[0] = orig[0]
		arr[0] = diff[0]
		for i := 1; i < n; i++ {
			diff[i] = orig[i] - orig[i-1]
			arr[i] = diff[i]
			addVis("set", []int{i}, nil, i, map[string]any{"i": i, "diff": diff[i]}, &VisualMeta{Mode: "bars", Signed: true, AuxLabel: "orig", AuxArray: orig, Pointers: []PointerTag{{Index: i, Label: "diff", Color: "swap"}}, Badge: fmt.Sprintf("diff[%d] = %d", i, diff[i])}, nil, fmt.Sprintf("Build diff[%d] = %d", i, diff[i]))
		}
		l, r, delta := 1, n-2, 10
		if l <= r && l >= 0 && r < n {
			diff[l] += delta
			arr[l] = diff[l]
			addVis("mark", []int{l}, nil, l, map[string]any{"l": l, "delta": delta}, &VisualMeta{Mode: "bars", Signed: true, AuxLabel: "orig", AuxArray: orig, Range: []int{l, r}, Pointers: []PointerTag{{Index: l, Label: "+10", Color: "pivot"}}, Badge: fmt.Sprintf("diff[%d] += %d", l, delta)}, nil, fmt.Sprintf("diff[%d] += %d -> %d", l, delta, diff[l]))
			if r+1 < n {
				diff[r+1] -= delta
				arr[r+1] = diff[r+1]
				addVis("mark", []int{r + 1}, nil, r+1, map[string]any{"r1": r + 1, "delta": -delta}, &VisualMeta{Mode: "bars", Signed: true, AuxLabel: "orig", AuxArray: orig, Range: []int{l, r}, Pointers: []PointerTag{{Index: r + 1, Label: "-10", Color: "pivot"}}, Badge: fmt.Sprintf("diff[%d] -= %d", r+1, delta)}, nil, fmt.Sprintf("diff[%d] -= %d -> %d", r+1, delta, diff[r+1]))
			}
		}
		sorted := []int{0}
		arr[0] = diff[0]
		for i := 1; i < n; i++ {
			arr[i] = arr[i-1] + diff[i]
			sorted = append(sorted, i)
			addVis("set", []int{i}, sorted, i, map[string]any{"i": i, "restored": arr[i]}, &VisualMeta{Mode: "bars", Signed: true, AuxLabel: "orig", AuxArray: orig, Range: []int{l, maxInt(l, r)}, Pointers: []PointerTag{{Index: i, Label: "sum", Color: "swap"}}, Badge: fmt.Sprintf("restore[%d] = %d", i, arr[i])}, nil, fmt.Sprintf("Reconstruct arr[%d] = %d", i, arr[i]))
		}
		addVis("done", nil, allIdx(n), -1, nil, &VisualMeta{Mode: "bars", Signed: true, AuxLabel: "orig", AuxArray: orig, Range: []int{l, maxInt(l, r)}, Badge: "Range Updated"}, nil, "Difference array range update complete")

	case strings.Contains(lowerLesson, "kadane"):
		n := len(arr)
		cur, best := arr[0], arr[0]
		start, bestL, bestR := 0, 0, 0
		addVis("init", []int{0}, nil, 0, map[string]any{"cur": cur, "best": best}, &VisualMeta{Mode: "bars", Signed: true, Range: []int{0, 0}, BestRange: []int{0, 0}, Pointers: []PointerTag{{Index: 0, Label: "start"}}, Badge: fmt.Sprintf("cur=%d · best=%d", cur, best)}, nil, fmt.Sprintf("Kadane start: cur=%d, best=%d", cur, best))
		for i := 1; i < n; i++ {
			addVis("compare", []int{i}, nil, i, map[string]any{"i": i, "val": arr[i], "cur": cur, "best": best}, &VisualMeta{Mode: "bars", Signed: true, Range: []int{start, i}, BestRange: []int{bestL, bestR}, Pointers: []PointerTag{{Index: start, Label: "start"}, {Index: i, Label: "i", Color: "compare"}}, Badge: fmt.Sprintf("cur=%d · best=%d", cur, best)}, nil, fmt.Sprintf("Extend cur+%d=%d vs restart %d", arr[i], cur+arr[i], arr[i]))
			if cur+arr[i] < arr[i] {
				cur = arr[i]
				start = i
				addVis("mark", []int{i}, nil, i, map[string]any{"restart": i, "cur": cur}, &VisualMeta{Mode: "bars", Signed: true, Range: []int{start, i}, BestRange: []int{bestL, bestR}, Pointers: []PointerTag{{Index: i, Label: "restart", Color: "pivot"}}, Badge: fmt.Sprintf("restart cur=%d · best=%d", cur, best)}, nil, fmt.Sprintf("Restart subarray at %d (cur=%d)", i, cur))
			} else {
				cur += arr[i]
			}
			if cur > best {
				best = cur
				bestL, bestR = start, i
				var sub []int
				for k := bestL; k <= bestR; k++ {
					sub = append(sub, k)
				}
				addVis("sorted", nil, sub, bestR, map[string]any{"best": best, "range": fmt.Sprintf("%d..%d", bestL, bestR)}, &VisualMeta{Mode: "bars", Signed: true, Range: []int{start, i}, BestRange: []int{bestL, bestR}, Pointers: []PointerTag{{Index: bestL, Label: "bestL", Color: "sorted"}, {Index: bestR, Label: "bestR", Color: "sorted"}}, Badge: fmt.Sprintf("new best = %d", best)}, nil, fmt.Sprintf("New max subarray sum=%d on [%d..%d]", best, bestL, bestR))
			}
		}
		var opt []int
		for k := bestL; k <= bestR; k++ {
			opt = append(opt, k)
		}
		addVis("done", nil, opt, bestR, map[string]any{"max_subarray_sum": best}, &VisualMeta{Mode: "bars", Signed: true, BestRange: []int{bestL, bestR}, Badge: fmt.Sprintf("max sum = %d [%d..%d]", best, bestL, bestR)}, nil, fmt.Sprintf("Max Subarray Sum = %d", best))

	case strings.Contains(lowerLesson, "stock"):
		n := len(arr)
		minPrice, minIdx := arr[0], 0
		maxProfit, buyIdx, sellIdx := 0, 0, 0
		addVis("init", []int{0}, nil, 0, map[string]any{"min_price": minPrice, "max_profit": 0}, &VisualMeta{Mode: "line_chart", Pointers: []PointerTag{{Index: 0, Label: "BUY", Color: "pivot"}}, Badge: fmt.Sprintf("min=%d · profit=0", minPrice)}, nil, "Best Time to Buy & Sell Stock")
		for i := 1; i < n; i++ {
			profit := arr[i] - minPrice
			var bestRng []int
			if maxProfit > 0 {
				bestRng = []int{buyIdx, sellIdx}
			}
			addVis("compare", []int{minIdx, i}, nil, minIdx, map[string]any{"day": i, "price": arr[i], "min_price": minPrice, "profit": profit}, &VisualMeta{Mode: "line_chart", Pointers: []PointerTag{{Index: minIdx, Label: "BUY", Color: "pivot"}, {Index: i, Label: "DAY", Color: "compare"}}, BestRange: bestRng, Badge: fmt.Sprintf("min=%d · profit=%d · best=%d", minPrice, profit, maxProfit)}, nil, fmt.Sprintf("Day %d price=%d, profit=%d", i, arr[i], profit))
			if arr[i] < minPrice {
				minPrice = arr[i]
				minIdx = i
				addVis("mark", []int{i}, nil, i, map[string]any{"new_min": minPrice}, &VisualMeta{Mode: "line_chart", Pointers: []PointerTag{{Index: minIdx, Label: "BUY", Color: "pivot"}}, BestRange: bestRng, Badge: fmt.Sprintf("new min=%d · best=%d", minPrice, maxProfit)}, nil, fmt.Sprintf("Lower buy price %d at day %d", minPrice, i))
			} else if profit > maxProfit {
				maxProfit = profit
				buyIdx, sellIdx = minIdx, i
				addVis("sorted", nil, []int{buyIdx, sellIdx}, sellIdx, map[string]any{"buy": buyIdx, "sell": sellIdx, "max_profit": maxProfit}, &VisualMeta{Mode: "line_chart", Pointers: []PointerTag{{Index: buyIdx, Label: "BUY", Color: "sorted"}, {Index: sellIdx, Label: "SELL", Color: "sorted"}}, BestRange: []int{buyIdx, sellIdx}, Badge: fmt.Sprintf("best profit = +%d", maxProfit)}, nil, fmt.Sprintf("New max profit=%d (buy %d -> sell %d)", maxProfit, buyIdx, sellIdx))
			}
		}
		var pair []int
		if maxProfit > 0 {
			pair = []int{buyIdx, sellIdx}
		}
		addVis("done", nil, pair, sellIdx, map[string]any{"max_profit": maxProfit}, &VisualMeta{Mode: "line_chart", Pointers: []PointerTag{{Index: buyIdx, Label: "BUY", Color: "sorted"}, {Index: sellIdx, Label: "SELL", Color: "sorted"}}, BestRange: pair, Badge: fmt.Sprintf("Max Profit = +%d", maxProfit)}, nil, fmt.Sprintf("Max Profit = %d", maxProfit))

	case strings.Contains(lowerLesson, "jump_game"):
		n := len(arr)
		addVis("init", []int{0}, nil, 0, map[string]any{"n": n, "farthest": 0}, &VisualMeta{Mode: "jump_track", Range: []int{0, 0}, Pointers: []PointerTag{{Index: 0, Label: "i"}}, Badge: "farthest = 0"}, nil, "Jump Game Greedy Reachability")
		farthest := 0
		var reached []int
		canReach := true
		for i := 0; i < n; i++ {
			addVis("compare", []int{i}, reached, farthest, map[string]any{"i": i, "jump": arr[i], "farthest": farthest}, &VisualMeta{Mode: "jump_track", Range: []int{i, minInt(n-1, i+maxInt(0, arr[i]))}, Pointers: []PointerTag{{Index: i, Label: "i", Color: "compare"}, {Index: minInt(n-1, farthest), Label: "reach", Color: "pivot"}}, Badge: fmt.Sprintf("farthest = %d", farthest)}, nil, fmt.Sprintf("At i=%d, jump=%d, farthest=%d", i, arr[i], farthest))
			if i > farthest {
				canReach = false
				addVis("mark", []int{i}, reached, farthest, map[string]any{"stuck_at": i}, &VisualMeta{Mode: "jump_track", Pointers: []PointerTag{{Index: i, Label: "stuck", Color: "swap"}, {Index: minInt(n-1, farthest), Label: "reach", Color: "pivot"}}, Badge: fmt.Sprintf("stuck at %d", i)}, nil, fmt.Sprintf("Cannot reach index %d", i))
				break
			}
			reached = append(reached, i)
			if i+arr[i] > farthest {
				farthest = i + arr[i]
				if farthest >= n-1 {
					farthest = n - 1
				}
				addVis("mark", []int{i, farthest}, reached, farthest, map[string]any{"farthest": farthest}, &VisualMeta{Mode: "jump_track", Range: []int{i, farthest}, Pointers: []PointerTag{{Index: i, Label: "from", Color: "compare"}, {Index: farthest, Label: "reach", Color: "pivot"}}, Badge: fmt.Sprintf("farthest = %d", farthest)}, nil, fmt.Sprintf("Extend farthest reach to %d", farthest))
			}
		}
		if canReach {
			reached = allIdx(n)
		}
		addVis("done", nil, reached, farthest, map[string]any{"reachable": canReach}, &VisualMeta{Mode: "jump_track", Pointers: []PointerTag{{Index: farthest, Label: "reach", Color: "sorted"}}, Badge: fmt.Sprintf("reachable = %v", canReach)}, nil, fmt.Sprintf("Reach end: %v", canReach))

	// --- Unit 05: Dynamic Programming (4) ---
	case strings.Contains(lowerLesson, "climbing_stairs"):
		n := len(arr)
		if n < 5 {
			n = 7
		}
		if n > 12 {
			n = 12
		}
		arr = make([]int, n)
		arr[0] = 1
		if n > 1 {
			arr[1] = 1
		}
		addVis("init", nil, []int{0, 1}, -1, map[string]any{"n": n}, &VisualMeta{Mode: "dp_stairs", Badge: "dp[0]=1, dp[1]=1"}, nil, "Climbing Stairs DP (dp[i] = dp[i-1] + dp[i-2])")
		sorted := []int{0, 1}
		for i := 2; i < n; i++ {
			addVis("compare", []int{i - 1, i - 2}, sorted, i, map[string]any{"i": i, "prev1": arr[i-1], "prev2": arr[i-2]}, &VisualMeta{Mode: "dp_stairs", Pointers: []PointerTag{{Index: i - 2, Label: "-2", Color: "compare"}, {Index: i - 1, Label: "-1", Color: "compare"}, {Index: i, Label: "i", Color: "pivot"}}, Badge: fmt.Sprintf("dp[%d] = %d + %d", i, arr[i-1], arr[i-2])}, nil, fmt.Sprintf("dp[%d] = dp[%d](%d) + dp[%d](%d)", i, i-1, arr[i-1], i-2, arr[i-2]))
			arr[i] = arr[i-1] + arr[i-2]
			sorted = append(sorted, i)
			addVis("set", []int{i}, sorted, i, map[string]any{"i": i, "dp_i": arr[i]}, &VisualMeta{Mode: "dp_stairs", Pointers: []PointerTag{{Index: i, Label: fmt.Sprintf("dp=%d", arr[i]), Color: "swap"}}, Badge: fmt.Sprintf("dp[%d] = %d", i, arr[i])}, nil, fmt.Sprintf("Set dp[%d] = %d", i, arr[i]))
		}
		addVis("done", nil, allIdx(n), -1, map[string]any{"ways": arr[n-1]}, &VisualMeta{Mode: "dp_stairs", Pointers: []PointerTag{{Index: n - 1, Label: fmt.Sprintf("ways=%d", arr[n-1]), Color: "sorted"}}, Badge: fmt.Sprintf("ways = %d", arr[n-1])}, nil, fmt.Sprintf("Ways to reach step %d = %d", n-1, arr[n-1]))

	case strings.Contains(lowerLesson, "house_robber"):
		nums := append([]int(nil), arr...)
		n := len(nums)
		addVis("init", nil, nil, -1, map[string]any{"n": n}, &VisualMeta{Mode: "dp_cards", AuxLabel: "nums", AuxArray: nums, Badge: "House Robber DP"}, nil, "House Robber DP: rob vs skip")
		if n > 1 && nums[1] < nums[0] {
			arr[1] = nums[0]
			addVis("set", []int{1}, []int{0, 1}, 1, map[string]any{"i": 1, "dp": arr[1]}, &VisualMeta{Mode: "dp_cards", AuxLabel: "nums", AuxArray: nums, Pointers: []PointerTag{{Index: 1, Label: "i", Color: "swap"}}, Badge: fmt.Sprintf("dp[1] = max(%d,%d) = %d", nums[0], nums[1], arr[1])}, nil, fmt.Sprintf("dp[1] = max(%d, %d) = %d", nums[0], nums[1], arr[1]))
		}
		sorted := []int{0}
		if n > 1 {
			sorted = append(sorted, 1)
		}
		for i := 2; i < n; i++ {
			take := arr[i-2] + nums[i]
			skip := arr[i-1]
			addVis("compare", []int{i - 2, i - 1, i}, sorted, i, map[string]any{"i": i, "take": take, "skip": skip}, &VisualMeta{Mode: "dp_cards", AuxLabel: "nums", AuxArray: nums, Pointers: []PointerTag{{Index: i - 2, Label: "take-2", Color: "compare"}, {Index: i - 1, Label: "skip-1", Color: "compare"}, {Index: i, Label: "i", Color: "pivot"}}, Badge: fmt.Sprintf("take=%d vs skip=%d", take, skip)}, nil, fmt.Sprintf("House %d: take=%d vs skip=%d", i, take, skip))
			if take > skip {
				arr[i] = take
			} else {
				arr[i] = skip
			}
			sorted = append(sorted, i)
			addVis("set", []int{i}, sorted, i, map[string]any{"i": i, "dp": arr[i]}, &VisualMeta{Mode: "dp_cards", AuxLabel: "nums", AuxArray: nums, Pointers: []PointerTag{{Index: i, Label: "dp[i]", Color: "swap"}}, Badge: fmt.Sprintf("dp[%d] = %d", i, arr[i])}, nil, fmt.Sprintf("dp[%d] = %d", i, arr[i]))
		}
		addVis("done", nil, allIdx(n), -1, map[string]any{"max_loot": arr[n-1]}, &VisualMeta{Mode: "dp_cards", AuxLabel: "nums", AuxArray: nums, Badge: fmt.Sprintf("max loot = %d", arr[n-1])}, nil, fmt.Sprintf("Max loot = %d", arr[n-1]))

	case strings.Contains(lowerLesson, "coin_change"):
		coins := []int{1, 2, 5}
		if len(arr) >= 2 && len(arr) <= 5 {
			valid := true
			for _, c := range arr {
				if c <= 0 || c > 20 {
					valid = false
					break
				}
			}
			if valid {
				coins = append([]int(nil), arr...)
			}
		}
		amount := 11
		const inf = 99
		arr = make([]int, amount+1)
		for i := 1; i <= amount; i++ {
			arr[i] = inf
		}
		addVis("init", []int{0}, []int{0}, 0, map[string]any{"amount": amount, "coins": coins}, &VisualMeta{Mode: "dp_coins", AuxLabel: "coins", AuxArray: coins, Pointers: []PointerTag{{Index: 0, Label: "base", Color: "sorted"}}, Badge: fmt.Sprintf("target = %d", amount)}, nil, fmt.Sprintf("Coin Change DP (amount=%d, 99=INF)", amount))
		sorted := []int{0}
		for a := 1; a <= amount; a++ {
			for _, c := range coins {
				if c <= a && arr[a-c] != inf {
					cand := arr[a-c] + 1
					addVis("compare", []int{a - c, a}, sorted, a, map[string]any{"a": a, "coin": c, "cand": cand, "cur": arr[a]}, &VisualMeta{Mode: "dp_coins", AuxLabel: "coins", AuxArray: coins, Pointers: []PointerTag{{Index: a - c, Label: fmt.Sprintf("-%d", c), Color: "compare"}, {Index: a, Label: "amt", Color: "pivot"}}, Badge: fmt.Sprintf("coin %d -> dp[%d]+1 = %d", c, a-c, cand)}, nil, fmt.Sprintf("Try coin %d for amount %d: dp[%d]+1=%d", c, a, a-c, cand))
					if cand < arr[a] {
						arr[a] = cand
						addVis("set", []int{a}, sorted, a, map[string]any{"a": a, "dp_a": arr[a]}, &VisualMeta{Mode: "dp_coins", AuxLabel: "coins", AuxArray: coins, Pointers: []PointerTag{{Index: a, Label: "min", Color: "swap"}}, Badge: fmt.Sprintf("dp[%d] = %d (coin %d)", a, arr[a], c)}, nil, fmt.Sprintf("Update dp[%d] = %d", a, arr[a]))
					}
				}
			}
			if arr[a] < inf {
				sorted = append(sorted, a)
			}
		}
		addVis("done", nil, sorted, amount, map[string]any{"min_coins": arr[amount]}, &VisualMeta{Mode: "dp_coins", AuxLabel: "coins", AuxArray: coins, Pointers: []PointerTag{{Index: amount, Label: "ans", Color: "sorted"}}, Badge: fmt.Sprintf("min coins = %d", arr[amount])}, nil, fmt.Sprintf("Min coins for %d = %d", amount, arr[amount]))

	case strings.Contains(lowerLesson, "lis_dp"):
		nums := append([]int(nil), arr...)
		n := len(nums)
		for i := 0; i < n; i++ {
			arr[i] = 1
		}
		addVis("init", nil, nil, -1, map[string]any{"nums": nums}, &VisualMeta{Mode: "dp_cards", AuxLabel: "nums", AuxArray: nums, Badge: "LIS DP · best = 1"}, nil, "LIS DP: visualizing dp[i] lengths (initialized to 1)")
		best := 1
		for i := 1; i < n; i++ {
			for j := 0; j < i; j++ {
				addVis("compare", []int{j, i}, nil, i, map[string]any{"i": i, "j": j, "nums_j": nums[j], "nums_i": nums[i]}, &VisualMeta{Mode: "dp_cards", AuxLabel: "nums", AuxArray: nums, Pointers: []PointerTag{{Index: j, Label: "j", Color: "compare"}, {Index: i, Label: "i", Color: "pivot"}}, Badge: fmt.Sprintf("nums[%d]=%d < nums[%d]=%d ? · best=%d", j, nums[j], i, nums[i], best)}, nil, fmt.Sprintf("Check nums[%d]=%d < nums[%d]=%d", j, nums[j], i, nums[i]))
				if nums[j] < nums[i] && arr[j]+1 > arr[i] {
					arr[i] = arr[j] + 1
					if arr[i] > best {
						best = arr[i]
					}
					addVis("set", []int{i}, nil, i, map[string]any{"i": i, "dp_i": arr[i], "best": best}, &VisualMeta{Mode: "dp_cards", AuxLabel: "nums", AuxArray: nums, Pointers: []PointerTag{{Index: j, Label: "from", Color: "sorted"}, {Index: i, Label: "i", Color: "swap"}}, Badge: fmt.Sprintf("dp[%d] = %d · best = %d", i, arr[i], best)}, nil, fmt.Sprintf("Extend LIS -> dp[%d] = %d", i, arr[i]))
				}
			}
		}
		addVis("done", nil, allIdx(n), -1, map[string]any{"lis_length": best}, &VisualMeta{Mode: "dp_cards", AuxLabel: "nums", AuxArray: nums, Badge: fmt.Sprintf("LIS length = %d", best)}, nil, fmt.Sprintf("LIS length = %d", best))

	// --- Unit 06: Math, Monotonic Stack & Sieve (3) ---
	case strings.Contains(lowerLesson, "gcd"):
		n := len(arr)
		orig := append([]int(nil), arr...)
		addVis("init", nil, nil, -1, map[string]any{"n": n}, &VisualMeta{Mode: "gcd_flow", AuxLabel: "orig", AuxArray: orig, Pointers: []PointerTag{{Index: 0, Label: "cur"}}, Badge: "Euclidean GCD"}, nil, "Euclidean GCD Reduction across array")
		cur := arr[0]
		if cur < 0 {
			cur = -cur
		}
		arr[0] = cur
		sorted := []int{0}
		for i := 1; i < n; i++ {
			b := arr[i]
			if b < 0 {
				b = -b
			}
			a := cur
			addVis("compare", []int{i - 1, i}, sorted, i, map[string]any{"a": a, "b": b}, &VisualMeta{Mode: "gcd_flow", AuxLabel: "orig", AuxArray: orig, Pointers: []PointerTag{{Index: i - 1, Label: "a", Color: "pivot"}, {Index: i, Label: "b", Color: "compare"}}, Badge: fmt.Sprintf("gcd(%d, %d)", a, b)}, nil, fmt.Sprintf("Compute gcd(%d, %d)", a, b))
			origA, origB := a, b
			for b != 0 {
				a, b = b, a%b
			}
			cur = a
			arr[i] = cur
			sorted = append(sorted, i)
			addVis("set", []int{i}, sorted, i, map[string]any{"gcd": cur}, &VisualMeta{Mode: "gcd_flow", AuxLabel: "orig", AuxArray: orig, Pointers: []PointerTag{{Index: i, Label: fmt.Sprintf("=%d", cur), Color: "swap"}}, Badge: fmt.Sprintf("gcd(%d, %d) = %d", origA, origB, cur)}, nil, fmt.Sprintf("Prefix gcd[0..%d] = %d", i, cur))
		}
		addVis("done", nil, allIdx(n), -1, map[string]any{"gcd": cur}, &VisualMeta{Mode: "gcd_flow", AuxLabel: "orig", AuxArray: orig, Badge: fmt.Sprintf("Array GCD = %d", cur)}, nil, fmt.Sprintf("Array GCD = %d", cur))

	case strings.Contains(lowerLesson, "next_greater"):
		nums := append([]int(nil), arr...)
		n := len(nums)
		for i := 0; i < n; i++ {
			arr[i] = -1
		}
		stackVals := func(st []int) []int {
			vals := make([]int, len(st))
			for k, idx := range st {
				vals[k] = nums[idx]
			}
			return vals
		}
		addVis("init", nil, nil, -1, map[string]any{"nums": nums}, &VisualMeta{Mode: "stack", AuxLabel: "nums", AuxArray: nums, Badge: "Monotonic Stack"}, nil, "Monotonic Stack: Next Greater Element (-1 if none)")
		var stack []int
		var resolved []int
		for i := 0; i < n; i++ {
			addVis("mark", []int{i}, resolved, i, map[string]any{"i": i, "val": nums[i], "stack": stack}, &VisualMeta{Mode: "stack", AuxLabel: "nums", AuxArray: nums, Stack: stack, StackVals: stackVals(stack), Pointers: []PointerTag{{Index: i, Label: "i", Color: "pivot"}}, Badge: fmt.Sprintf("scan nums[%d] = %d", i, nums[i])}, nil, fmt.Sprintf("Process nums[%d]=%d", i, nums[i]))
			for len(stack) > 0 && nums[i] > nums[stack[len(stack)-1]] {
				top := stack[len(stack)-1]
				stack = stack[:len(stack)-1]
				addVis("compare", []int{top, i}, resolved, i, map[string]any{"top": top, "top_val": nums[top], "cur": nums[i]}, &VisualMeta{Mode: "stack", AuxLabel: "nums", AuxArray: nums, Stack: stack, StackVals: stackVals(stack), Pointers: []PointerTag{{Index: top, Label: "pop", Color: "compare"}, {Index: i, Label: "cur", Color: "pivot"}}, Badge: fmt.Sprintf("%d > %d -> pop [%d]", nums[i], nums[top], top)}, nil, fmt.Sprintf("nums[%d]=%d > nums[%d]=%d -> resolve", i, nums[i], top, nums[top]))
				arr[top] = nums[i]
				resolved = append(resolved, top)
				addVis("set", []int{top}, resolved, i, map[string]any{"ans_idx": top, "next_greater": nums[i]}, &VisualMeta{Mode: "stack", AuxLabel: "nums", AuxArray: nums, Stack: stack, StackVals: stackVals(stack), Pointers: []PointerTag{{Index: top, Label: "ans", Color: "swap"}, {Index: i, Label: "i", Color: "pivot"}}, Badge: fmt.Sprintf("ans[%d] = %d", top, nums[i])}, nil, fmt.Sprintf("ans[%d] = %d", top, nums[i]))
			}
			stack = append(stack, i)
			addVis("mark", []int{i}, resolved, i, map[string]any{"push": i, "val": nums[i]}, &VisualMeta{Mode: "stack", AuxLabel: "nums", AuxArray: nums, Stack: stack, StackVals: stackVals(stack), Pointers: []PointerTag{{Index: i, Label: "push", Color: "pivot"}}, Badge: fmt.Sprintf("push index %d (%d)", i, nums[i])}, nil, fmt.Sprintf("Push index %d (%d) onto stack", i, nums[i]))
		}
		addVis("done", nil, resolved, -1, nil, &VisualMeta{Mode: "stack", AuxLabel: "nums", AuxArray: nums, Stack: stack, StackVals: stackVals(stack), Badge: "Done (-1 = none)"}, nil, fmt.Sprintf("Next greater elements: %v", arr))

	case strings.Contains(lowerLesson, "sieve"):
		n := 16
		if len(arr) >= 6 && len(arr) <= 24 {
			n = len(arr)
		}
		arr = make([]int, n)
		for i := 2; i < n; i++ {
			arr[i] = 1
		}
		addVis("init", nil, nil, -1, map[string]any{"limit": n - 1}, &VisualMeta{Mode: "sieve_grid", Badge: fmt.Sprintf("Sieve [0..%d]", n-1)}, nil, fmt.Sprintf("Sieve of Eratosthenes [0..%d] (1=prime, 0=composite)", n-1))
		var primes []int
		for p := 2; p*p < n; p++ {
			if arr[p] == 1 {
				addVis("mark", []int{p}, primes, p, map[string]any{"prime": p}, &VisualMeta{Mode: "sieve_grid", Pointers: []PointerTag{{Index: p, Label: "prime", Color: "pivot"}}, Badge: fmt.Sprintf("prime = %d", p)}, nil, fmt.Sprintf("Found prime %d, cross out multiples", p))
				for m := p * p; m < n; m += p {
					if arr[m] != 0 {
						arr[m] = 0
						addVis("set", []int{m}, primes, p, map[string]any{"prime": p, "composite": m}, &VisualMeta{Mode: "sieve_grid", Pointers: []PointerTag{{Index: p, Label: "p", Color: "pivot"}, {Index: m, Label: "cross", Color: "swap"}}, Badge: fmt.Sprintf("%d = %d×%d", m, p, m/p)}, nil, fmt.Sprintf("Mark %d composite (%d*%d)", m, p, m/p))
					}
				}
			}
		}
		for i := 2; i < n; i++ {
			if arr[i] == 1 {
				primes = append(primes, i)
			}
		}
		addVis("done", nil, primes, -1, map[string]any{"primes": primes}, &VisualMeta{Mode: "sieve_grid", Badge: fmt.Sprintf("%d primes < %d", len(primes), n)}, nil, fmt.Sprintf("Primes < %d: %v", n, primes))

	// --- Unit 07: Recursion & Binary Tree ---
	case strings.Contains(lowerLesson, "fibonacci") || strings.Contains(lowerLesson, "fib_tree") || (strings.Contains(lowerCode, "fib(") && (strings.Contains(lowerCode, "fib(n - 1)") || strings.Contains(lowerCode, "fib(n-1)"))):
		n := 5
		if len(arr) > 0 {
			n = arr[0]
		}
		if n < 0 {
			n = 0
		}
		if n > 6 {
			n = 6
		}

		// Locate exact user lines for recursion phases when available
		codeLines := strings.Split(strings.ReplaceAll(req.Code, "\r\n", "\n"), "\n")
		findLine := func(matchers ...string) int {
			for idx, raw := range codeLines {
				l := strings.ToLower(strings.TrimSpace(raw))
				if l == "" || strings.HasPrefix(l, "//") || strings.HasPrefix(l, "#") {
					continue
				}
				for _, m := range matchers {
					if strings.Contains(l, m) {
						return idx + 1
					}
				}
			}
			return 0
		}
		fnLine := findLine("int fib(", "fib(")
		condLine := findLine("n <= 1", "n<=1", "n < 2", "n<2")
		baseRetLine := findLine("return n;")
		leftLine := findLine("fib(n - 1)", "fib(n-1)")
		rightLine := findLine("fib(n - 2)", "fib(n-2)")
		combineLine := findLine("left + right", "return fib(")

		var nodes []TreeNode
		addTreeStep := func(typ string, lineNo int, activeID int, valArr []int, vars map[string]any, msg string) {
			if len(steps) >= maxSteps {
				return
			}
			stepNum++
			cpNodes := append([]TreeNode(nil), nodes...)
			var lines []int
			if lineNo > 0 {
				lines = []int{lineNo}
			} else {
				lines = hints.linesFor(typ, false)
			}
			primaryLine := 0
			if len(lines) > 0 {
				primaryLine = lines[0]
			}
			steps = append(steps, TraceStep{
				Step:    stepNum,
				Type:    typ,
				Array:   append([]int(nil), valArr...),
				Pivot:   -1,
				Line:    primaryLine,
				Lines:   lines,
				Vars:    vars,
				Tree:    &TreeSnapshot{RootLabel: fmt.Sprintf("fib(%d)", n), Nodes: cpNodes, ActiveID: activeID},
				Visual:  &VisualMeta{Mode: "tree", Badge: fmt.Sprintf("fib(%d) · calls=%d", n, len(cpNodes))},
				Message: msg,
			})
		}

		var dfs func(val, parentID int, side string, depth int) int
		dfs = func(val, parentID int, side string, depth int) int {
			nodeID := len(nodes)
			nodes = append(nodes, TreeNode{
				ID:     nodeID,
				Parent: parentID,
				Side:   side,
				Label:  fmt.Sprintf("fib(%d)", val),
				State:  "active",
				Depth:  depth,
			})
			if nodeID == 0 {
				addTreeStep("init", fnLine, nodeID, []int{val}, map[string]any{"n": val, "calls": len(nodes), "depth": depth}, fmt.Sprintf("Start Fibonacci recursion tree: fib(%d)", val))
			}

			nodes[nodeID].State = "active"
			addTreeStep("compare", condLine, nodeID, []int{val}, map[string]any{"call": fmt.Sprintf("fib(%d)", val), "depth": depth, "calls": len(nodes)}, fmt.Sprintf("Enter fib(%d): check n <= 1", val))

			if val <= 1 {
				nodes[nodeID].State = "base"
				nodes[nodeID].Value = fmt.Sprintf("%d", val)
				addTreeStep("sorted", baseRetLine, nodeID, []int{val}, map[string]any{"call": fmt.Sprintf("fib(%d)", val), "return": val, "calls": len(nodes)}, fmt.Sprintf("Base case fib(%d) returns %d", val, val))
				return val
			}

			nodes[nodeID].State = "pending"
			addTreeStep("mark", leftLine, nodeID, []int{val}, map[string]any{"call": fmt.Sprintf("fib(%d)", val), "branch": fmt.Sprintf("fib(%d)", val-1), "calls": len(nodes)}, fmt.Sprintf("fib(%d) -> branch left fib(%d)", val, val-1))
			leftVal := dfs(val-1, nodeID, "L", depth+1)

			nodes[nodeID].State = "pending"
			addTreeStep("mark", rightLine, nodeID, []int{val, leftVal}, map[string]any{"call": fmt.Sprintf("fib(%d)", val), "left": leftVal, "branch": fmt.Sprintf("fib(%d)", val-2), "calls": len(nodes)}, fmt.Sprintf("fib(%d) -> branch right fib(%d) (left=%d)", val, val-2, leftVal))
			rightVal := dfs(val-2, nodeID, "R", depth+1)

			res := leftVal + rightVal
			nodes[nodeID].State = "done"
			nodes[nodeID].Value = fmt.Sprintf("%d", res)
			addTreeStep("set", combineLine, nodeID, []int{res}, map[string]any{"call": fmt.Sprintf("fib(%d)", val), "left": leftVal, "right": rightVal, "return": res, "calls": len(nodes)}, fmt.Sprintf("fib(%d) = %d + %d = %d", val, leftVal, rightVal, res))
			return res
		}

		ans := dfs(n, -1, "", 0)
		arr = []int{ans}
		addTreeStep("done", combineLine, 0, []int{ans}, map[string]any{"n": n, "fib(n)": ans, "total_calls": len(nodes)}, fmt.Sprintf("Done: fib(%d) = %d (%d total calls)", n, ans, len(nodes)))

	default:
		// Bubble sort default tracer (also respects descending if `arr[j] < arr[j+1]` is written)
		desc := strings.Contains(lowerCode, "arr[j] < arr[j + 1]") || strings.Contains(lowerCode, "arr[j]<arr[j+1]") ||
			strings.Contains(lowerCode, "arr[j] < arr[j+1]")
		addVis("init", nil, nil, -1, map[string]any{"n": len(arr)}, &VisualMeta{Mode: "bars", Badge: "Bubble Sort"}, nil, fmt.Sprintf("Initialized array of %d elements", len(arr)))
		n := len(arr)
		var sorted []int
		for i := 0; i < n-1; i++ {
			swapped := false
			for j := 0; j < n-1-i; j++ {
				ptrs := []PointerTag{{Index: j, Label: "j", Color: "compare"}, {Index: j + 1, Label: "j+1", Color: "compare"}}
				addVis("compare", []int{j, j + 1}, sorted, -1, map[string]any{"i": i, "j": j}, &VisualMeta{Mode: "bars", Range: []int{0, n - 1 - i}, Pointers: ptrs, Badge: fmt.Sprintf("pass %d", i+1)}, nil, fmt.Sprintf("Compare arr[%d]=%d and arr[%d]=%d", j, arr[j], j+1, arr[j+1]))
				needSwap := arr[j] > arr[j+1]
				if desc {
					needSwap = arr[j] < arr[j+1]
				}
				if needSwap {
					arr[j], arr[j+1] = arr[j+1], arr[j]
					swapped = true
					ptrsSwap := []PointerTag{{Index: j, Label: "j", Color: "swap"}, {Index: j + 1, Label: "j+1", Color: "swap"}}
					addVis("swap", []int{j, j + 1}, sorted, -1, map[string]any{"i": i, "j": j}, &VisualMeta{Mode: "bars", Range: []int{0, n - 1 - i}, Pointers: ptrsSwap, Badge: fmt.Sprintf("pass %d", i+1)}, nil, fmt.Sprintf("Swap arr[%d] <-> arr[%d]", j, j+1))
				}
			}
			sorted = append(sorted, n-1-i)
			addVis("sorted", nil, sorted, -1, map[string]any{"pass": i + 1}, &VisualMeta{Mode: "bars", Pointers: []PointerTag{{Index: n - 1 - i, Label: "done", Color: "sorted"}}, Badge: fmt.Sprintf("pass %d done", i+1)}, nil, fmt.Sprintf("Pass %d complete: index %d sorted", i+1, n-1-i))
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
		addVis("done", nil, sorted, -1, nil, &VisualMeta{Mode: "bars", Badge: "Sorted"}, nil, fmt.Sprintf("Bubble sort finished: %v", arr))
	}

	return ExecuteResult{
		Status:  "ok",
		Engine:  engine,
		Steps:   steps,
		Stdout:  fmt.Sprintf("Result: %v\n", arr),
		Warning: warning,
	}
}

func minInt(a, b int) int {
	if a < b {
		return a
	}
	return b
}

func maxInt(a, b int) int {
	if a > b {
		return a
	}
	return b
}

func sortIntsAsc(a []int) {
	for i := 1; i < len(a); i++ {
		k := a[i]
		j := i - 1
		for j >= 0 && a[j] > k {
			a[j+1] = a[j]
			j--
		}
		a[j+1] = k
	}
}

func executeBuiltinCppTracer(req ExecuteRequest, maxSteps int) ExecuteResult {
	return executeBuiltinAlgoTracer(
		req,
		maxSteps,
		"builtin-cpp-tracer",
		"No native C++ compiler (g++/clang++) found in libraries/bin/"+config.PlatformArchKey()+" or PATH; executed via built-in educational C++ tracer.",
	)
}
