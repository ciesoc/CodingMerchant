import cm_tracer as cm

arr = cm.read_input([38, 27, 43, 3, 9, 82, 10])
cm.CM_INIT(arr, "Initialized Merge Sort")

def msort(l, r):
    if l >= r:
        return
    mid = (l + r) // 2
    cm.CM_MARK(arr, mid, mid, [], f"Split [{l}..{r}] at {mid}")
    msort(l, mid)
    msort(mid + 1, r)
    left, right = arr[l:mid + 1], arr[mid + 1:r + 1]
    i = j = 0
    k = l
    while i < len(left) and j < len(right):
        cm.CM_COMPARE(arr, l + i, mid + 1 + j, [], f"Compare {left[i]} vs {right[j]}")
        if left[i] <= right[j]:
            arr[k] = left[i]; i += 1
        else:
            arr[k] = right[j]; j += 1
        cm.CM_SET(arr, k, [], f"Set arr[{k}]={arr[k]}")
        k += 1
    while i < len(left):
        arr[k] = left[i]; i += 1
        cm.CM_SET(arr, k, [], f"Copy left {arr[k]}")
        k += 1
    while j < len(right):
        arr[k] = right[j]; j += 1
        cm.CM_SET(arr, k, [], f"Copy right {arr[k]}")
        k += 1
    cm.CM_SORTED(arr, [], f"Merged [{l}..{r}]")

msort(0, len(arr) - 1)
cm.CM_DONE(arr, list(range(len(arr))), "Merge Sort completed")
