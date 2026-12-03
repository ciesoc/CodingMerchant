import cm_tracer as cm

arr = cm.read_input([10, 22, 35, 47, 58, 69, 81])
n = len(arr)
sorted_idx = []
cm.CM_INIT(arr, "Two-Pointer Array Reverse")
l, r = 0, n - 1
while l < r:
    cm.CM_COMPARE(arr, l, r, sorted_idx, f"Select pair arr[{l}]={arr[l]} and arr[{r}]={arr[r]}", {"left": l, "right": r})
    arr[l], arr[r] = arr[r], arr[l]
    sorted_idx.extend([l, r])
    cm.CM_SWAP(arr, l, r, sorted_idx, f"Swap arr[{l}] <-> arr[{r}]")
    l += 1; r -= 1
cm.CM_DONE(arr, list(range(n)), "Array reversed")
