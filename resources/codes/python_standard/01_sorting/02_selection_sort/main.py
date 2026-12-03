import cm_tracer as cm

arr = cm.read_input([29, 10, 14, 37, 13, 55, 8])
n = len(arr)
sorted_idx = []
cm.CM_INIT(arr, "Initialized Selection Sort")
for i in range(n - 1):
    min_idx = i
    for j in range(i + 1, n):
        cm.CM_COMPARE(arr, min_idx, j, sorted_idx, f"Compare arr[{j}]={arr[j]} vs min={arr[min_idx]}", {"i": i, "j": j, "min_idx": min_idx})
        if arr[j] < arr[min_idx]:
            min_idx = j
            cm.CM_MARK(arr, min_idx, min_idx, sorted_idx, f"New minimum at {min_idx}")
    if min_idx != i:
        arr[i], arr[min_idx] = arr[min_idx], arr[i]
        cm.CM_SWAP(arr, i, min_idx, sorted_idx, f"Swap {i} <-> {min_idx}")
    sorted_idx.append(i)
    cm.CM_SORTED(arr, sorted_idx, f"Position {i} sorted")
cm.CM_DONE(arr, list(range(n)), "Selection Sort completed")
