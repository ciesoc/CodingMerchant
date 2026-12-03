import cm_tracer as cm

arr = cm.read_input([64, 34, 25, 12, 22, 11, 90])
n = len(arr)
sorted_idx = []
cm.CM_INIT(arr, "Initialized array for Bubble Sort")
for i in range(n - 1):
    swapped = False
    for j in range(n - 1 - i):
        cm.CM_COMPARE(arr, j, j + 1, sorted_idx, f"Compare arr[{j}]={arr[j]} and arr[{j+1}]={arr[j+1]}", {"i": i, "j": j})
        if arr[j] > arr[j + 1]:
            arr[j], arr[j + 1] = arr[j + 1], arr[j]
            swapped = True
            cm.CM_SWAP(arr, j, j + 1, sorted_idx, f"Swap arr[{j}] <-> arr[{j+1}]", {"i": i, "j": j})
    sorted_idx.append(n - 1 - i)
    cm.CM_SORTED(arr, sorted_idx, f"Pass {i+1} complete")
    if not swapped:
        for k in range(n - 2 - i, -1, -1):
            sorted_idx.append(k)
        break
cm.CM_DONE(arr, list(range(n)), "Bubble Sort completed")
