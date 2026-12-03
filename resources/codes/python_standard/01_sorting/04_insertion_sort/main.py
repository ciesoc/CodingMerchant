import cm_tracer as cm

arr = cm.read_input([12, 11, 13, 5, 6, 20, 3])
n = len(arr)
sorted_idx = [0]
cm.CM_INIT(arr, "Initialized Insertion Sort")
for i in range(1, n):
    key = arr[i]
    j = i - 1
    cm.CM_MARK(arr, i, i, sorted_idx, f"Pick key={key}")
    while j >= 0 and arr[j] > key:
        cm.CM_COMPARE(arr, j, j + 1, sorted_idx, f"Compare arr[{j}]={arr[j]} > key={key}")
        arr[j + 1] = arr[j]
        cm.CM_SET(arr, j + 1, sorted_idx, f"Shift to index {j+1}")
        j -= 1
    arr[j + 1] = key
    sorted_idx.append(i)
    cm.CM_SET(arr, j + 1, sorted_idx, f"Insert key={key} at {j+1}")
cm.CM_DONE(arr, list(range(n)), "Insertion Sort completed")
