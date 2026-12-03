import cm_tracer as cm

arr = cm.read_input([5, 14, 29, 48, 37, 21, 16, 8])
n = len(arr)
cm.CM_INIT(arr, "Find Peak Element via Binary Search")
lo, hi = 0, n - 1
while lo < hi:
    mid = lo + (hi - lo) // 2
    cm.CM_COMPARE(arr, mid, mid + 1, [], f"Slope arr[{mid}]={arr[mid]} vs arr[{mid+1}]={arr[mid+1]}", {"low": lo, "mid": mid, "high": hi})
    if arr[mid] < arr[mid + 1]:
        lo = mid + 1
        cm.CM_MARK(arr, lo, lo, [], f"Rising -> low={lo}", {"low": lo, "high": hi})
    else:
        hi = mid
        cm.CM_MARK(arr, hi, hi, [], f"Falling -> high={hi}", {"low": lo, "high": hi})
cm.CM_DONE(arr, [lo] if n > 0 else [], f"Peak at index {lo}", {"peak_index": lo})
