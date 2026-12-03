package main

import (
	"fmt"

	"CodingMerchant/libraries/go/cmtracer"
)

func main() {
	arr := cmtracer.ReadInput([]int{55, 19, 82, 31, 47, 8, 63})
	n := len(arr)
	var sorted []int

	cmtracer.Init(arr, "Initialized Go slice for Bubble Sort")

	for i := 0; i < n-1; i++ {
		swapped := false
		for j := 0; j < n-1-i; j++ {
			cmtracer.Compare(arr, j, j+1, sorted, map[string]any{"i": i, "j": j},
				fmt.Sprintf("Compare arr[%d]=%d and arr[%d]=%d", j, arr[j], j+1, arr[j+1]))
			if arr[j] > arr[j+1] {
				arr[j], arr[j+1] = arr[j+1], arr[j]
				swapped = true
				cmtracer.Swap(arr, j, j+1, sorted, map[string]any{"i": i, "j": j},
					fmt.Sprintf("Swap arr[%d] <-> arr[%d]", j, j+1))
			}
		}
		sorted = append(sorted, n-1-i)
		cmtracer.Sorted(arr, sorted, map[string]any{"pass": i + 1},
			fmt.Sprintf("Pass %d complete", i+1))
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
	cmtracer.Done(arr, sorted, fmt.Sprintf("Go Bubble Sort finished: %v", arr))
}
