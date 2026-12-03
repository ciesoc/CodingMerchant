import cm_tracer as cm

inp = cm.read_input([1, 1, 0, 0, 0, 0, 0, 0])
n = max(5, min(12, len(inp)))
arr = [0] * n
arr[0] = 1; arr[1] = 1
sorted_idx = [0, 1]
cm.CM_INIT(arr, f"Climbing Stairs DP (n={n})")
for i in range(2, n):
    cm.CM_COMPARE(arr, i - 1, i - 2, sorted_idx, f"dp[{i}] = {arr[i-1]} + {arr[i-2]}")
    arr[i] = arr[i - 1] + arr[i - 2]
    sorted_idx.append(i)
    cm.CM_SET(arr, i, sorted_idx, f"dp[{i}] = {arr[i]}")
cm.CM_DONE(arr, list(range(n)), f"Ways = {arr[n-1]}")
