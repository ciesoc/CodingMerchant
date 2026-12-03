import cm_tracer as cm

arr = sorted(cm.read_input([3, 9, 14, 21, 28, 35, 44, 57]))
n = len(arr)
target = arr[(n * 2) // 3] if n > 0 else 0
cm.CM_INIT(arr, f"Sorted array; target={target}", {"target": target})
lo, hi, found = 0, n - 1, -1
while lo <= hi:
    mid = lo + (hi - lo) // 2
    cm.CM_COMPARE(arr, mid, hi, [], f"Check mid={mid} ({arr[mid]}) vs {target}", {"low": lo, "mid": mid, "high": hi})
    if arr[mid] == target:
        found = mid
        cm.CM_SORTED(arr, [mid], f"Found {target} at {mid}", {"found": mid})
        break
    elif arr[mid] < target:
        lo = mid + 1
        cm.CM_MARK(arr, mid, mid, [], f"arr[mid] < target -> low={lo}", {"low": lo, "high": hi})
    else:
        hi = mid - 1
        cm.CM_MARK(arr, mid, mid, [], f"arr[mid] > target -> high={hi}", {"low": lo, "high": hi})
cm.CM_DONE(arr, [found] if found >= 0 else [], f"Binary search result = {found}", {"result": found})
