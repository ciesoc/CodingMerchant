import cm_tracer as cm

arr = cm.read_input([2, 0, 2, 1, 1, 0, 2, 1, 0])
n = len(arr)
pivot_val = 1 if all(0 <= v <= 2 for v in arr) else (sorted(arr)[n // 2] if n > 0 else 1)
cm.CM_INIT(arr, f"Dutch National Flag (mid={pivot_val})", {"pivot_val": pivot_val})
lo, mid, hi = 0, 0, n - 1
while mid <= hi:
    cm.CM_COMPARE(arr, mid, mid, [], f"Inspect arr[{mid}]={arr[mid]}", {"low": lo, "mid": mid, "high": hi})
    if arr[mid] < pivot_val:
        if lo != mid:
            arr[lo], arr[mid] = arr[mid], arr[lo]
            cm.CM_SWAP(arr, lo, mid, [], f"Swap < mid: {lo} <-> {mid}")
        lo += 1; mid += 1
    elif arr[mid] == pivot_val:
        cm.CM_MARK(arr, mid, mid, [], f"Equal to {pivot_val}")
        mid += 1
    else:
        if mid != hi:
            arr[mid], arr[hi] = arr[hi], arr[mid]
            cm.CM_SWAP(arr, mid, hi, [], f"Swap > mid: {mid} <-> {hi}")
        hi -= 1
cm.CM_DONE(arr, list(range(n)), "3-Way Partition complete")
