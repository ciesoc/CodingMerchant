import cm_tracer as cm

arr = cm.read_input([4, 2, 2, 8, 3, 3, 1, 6])
cm.CM_INIT(arr, "Initialized Counting Sort")
min_v, max_v = min(arr), max(arr)
cnt = [0] * (max_v - min_v + 1)
sorted_idx = []
for i, v in enumerate(arr):
    cnt[v - min_v] += 1
    cm.CM_MARK(arr, i, i, sorted_idx, f"Count[{v}]={cnt[v - min_v]}")
idx = 0
for off, c in enumerate(cnt):
    val = off + min_v
    for _ in range(c):
        arr[idx] = val
        sorted_idx.append(idx)
        cm.CM_SET(arr, idx, sorted_idx, f"Write arr[{idx}]={val}")
        idx += 1
cm.CM_DONE(arr, sorted_idx, "Counting Sort completed")
