import cm_tracer as cm

orig = cm.read_input([10, 12, 15, 11, 18, 20, 14])
n = len(orig)
arr = list(orig)
diff = [0] * n
cm.CM_INIT(arr, "Difference Array Range Add (+10 on [1..n-2])")
if n > 0:
    diff[0] = orig[0]
for i in range(1, n):
    diff[i] = orig[i] - orig[i - 1]
    arr[i] = diff[i]
    cm.CM_SET(arr, i, [], f"diff[{i}] = {diff[i]}")
l, r, delta = 1, n - 2, 10
if 0 <= l <= r < n:
    diff[l] += delta; arr[l] = diff[l]
    cm.CM_MARK(arr, l, l, [], f"diff[{l}] += {delta}")
    if r + 1 < n:
        diff[r + 1] -= delta; arr[r + 1] = diff[r + 1]
        cm.CM_MARK(arr, r + 1, r + 1, [], f"diff[{r+1}] -= {delta}")
sorted_idx = [0] if n > 0 else []
if n > 0:
    arr[0] = diff[0]
for i in range(1, n):
    arr[i] = arr[i - 1] + diff[i]
    sorted_idx.append(i)
    cm.CM_SET(arr, i, sorted_idx, f"Reconstruct arr[{i}] = {arr[i]}")
cm.CM_DONE(arr, list(range(n)), "Difference array update complete")
