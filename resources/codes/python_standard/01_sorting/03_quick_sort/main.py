import cm_tracer as cm

arr = cm.read_input([38, 27, 43, 3, 9, 82, 10])
sorted_idx = []
cm.CM_INIT(arr, "Initialized Quick Sort")

def qsort(lo, hi):
    if lo >= hi:
        if lo == hi and lo >= 0:
            sorted_idx.append(lo)
        return
    pivot = arr[hi]
    i = lo
    cm.CM_MARK(arr, hi, hi, sorted_idx, f"Choose pivot {pivot}")
    for j in range(lo, hi):
        cm.CM_COMPARE(arr, j, hi, sorted_idx, f"Compare arr[{j}]={arr[j]} vs pivot={pivot}")
        if arr[j] < pivot:
            if i != j:
                arr[i], arr[j] = arr[j], arr[i]
                cm.CM_SWAP(arr, i, j, sorted_idx, f"Swap {i} <-> {j}")
            i += 1
    if i != hi:
        arr[i], arr[hi] = arr[hi], arr[i]
        cm.CM_SWAP(arr, i, hi, sorted_idx, f"Place pivot at {i}")
    sorted_idx.append(i)
    cm.CM_SORTED(arr, sorted_idx, f"Pivot locked at {i}")
    qsort(lo, i - 1)
    qsort(i + 1, hi)

qsort(0, len(arr) - 1)
cm.CM_DONE(arr, list(range(len(arr))), "Quick Sort completed")
