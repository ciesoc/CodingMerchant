import cm_tracer as cm

arr = cm.read_input([170, 45, 75, 90, 802, 24, 2, 66])
cm.CM_INIT(arr, "Initialized Radix Sort")
max_v = max(arr)
exp = 1
while max_v // exp > 0:
    cm.CM_MARK(arr, 0, -1, [], f"Digit place exp={exp}")
    buckets = [[] for _ in range(10)]
    for i, v in enumerate(arr):
        d = (v // exp) % 10
        cm.CM_COMPARE(arr, i, i, [], f"arr[{i}]={v} -> bucket[{d}]")
        buckets[d].append(v)
    idx = 0
    for d, b in enumerate(buckets):
        for v in b:
            arr[idx] = v
            cm.CM_SET(arr, idx, [], f"Collect bucket[{d}] -> arr[{idx}]={v}")
            idx += 1
    exp *= 10
cm.CM_DONE(arr, list(range(len(arr))), "Radix Sort completed")
