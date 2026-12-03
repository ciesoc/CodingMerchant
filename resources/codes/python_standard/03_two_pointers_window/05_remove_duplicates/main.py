import cm_tracer as cm

arr = sorted(cm.read_input([1, 1, 2, 2, 2, 5, 7, 7, 9]))
n = len(arr)
sorted_idx = [0] if n > 0 else []
cm.CM_INIT(arr, "Remove Duplicates from Sorted Array")
slow = 0
for fast in range(1, n):
    cm.CM_COMPARE(arr, slow, fast, sorted_idx, f"Compare arr[{slow}]={arr[slow]} vs arr[{fast}]={arr[fast]}", {"slow": slow, "fast": fast})
    if arr[fast] != arr[slow]:
        slow += 1
        arr[slow] = arr[fast]
        sorted_idx.append(slow)
        cm.CM_SET(arr, slow, sorted_idx, f"Write unique arr[{slow}]={arr[slow]}")
cm.CM_DONE(arr, sorted_idx, f"Unique length = {slow + 1 if n > 0 else 0}")
