import cm_tracer as cm

arr = cm.read_input([3, 6, 2, 8, 5, 1, 7])
n = len(arr)
sorted_idx = [0] if n > 0 else []
cm.CM_INIT(arr, "Build In-Place Prefix Sum")
for i in range(1, n):
    cm.CM_COMPARE(arr, i - 1, i, sorted_idx, f"pref[{i}] = {arr[i-1]} + {arr[i]}", {"i": i})
    arr[i] += arr[i - 1]
    sorted_idx.append(i)
    cm.CM_SET(arr, i, sorted_idx, f"pref[{i}] = {arr[i]}")
cm.CM_DONE(arr, list(range(n)), "Prefix sum complete")
