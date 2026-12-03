import cm_tracer as cm

arr = cm.read_input([4, 2, 1, 7, 8, 1, 2, 8, 1, 0])
n = len(arr)
k = min(3, n)
cm.CM_INIT(arr, f"Sliding Window Max Sum (k={k})", {"k": k})
win_sum, best_start = 0, 0
for i in range(k):
    win_sum += arr[i]
    cm.CM_MARK(arr, i, i, [], f"Init window sum={win_sum}")
best = win_sum
for i in range(k, n):
    win_sum += arr[i] - arr[i - k]
    cm.CM_COMPARE(arr, i - k + 1, i, [], f"Window [{i-k+1}..{i}] sum={win_sum}", {"win_sum": win_sum, "best": best})
    if win_sum > best:
        best = win_sum
        best_start = i - k + 1
        cm.CM_MARK(arr, best_start, best_start, [], f"New best sum={best}")
cm.CM_DONE(arr, list(range(best_start, min(n, best_start + k))), f"Max window sum = {best}", {"max_sum": best})
