import cm_tracer as cm

arr = sorted(cm.read_input([2, 5, 5, 5, 8, 12, 16, 23]))
n = len(arr)
target = arr[n // 2] if n > 0 else 0
cm.CM_INIT(arr, f"Lower bound for target={target}", {"target": target})
lo, hi = 0, n
while lo < hi:
    mid = lo + (hi - lo) // 2
    cm.CM_COMPARE(arr, mid, mid, [], f"Check arr[{mid}]={arr[mid]} >= {target}", {"low": lo, "mid": mid, "high": hi})
    if arr[mid] >= target:
        hi = mid
        cm.CM_MARK(arr, mid, mid, [], f"Candidate -> high={hi}", {"low": lo, "high": hi})
    else:
        lo = mid + 1
        cm.CM_MARK(arr, mid, mid, [], f"Too small -> low={lo}", {"low": lo, "high": hi})
cm.CM_DONE(arr, [lo] if lo < n else [], f"Lower bound index = {lo}", {"lower_bound": lo})
