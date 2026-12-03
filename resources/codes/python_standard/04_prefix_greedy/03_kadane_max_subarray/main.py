import cm_tracer as cm

arr = cm.read_input([-2, 1, -3, 4, -1, 2, 1, -5, 4])
n = len(arr)
cur = best = arr[0] if n > 0 else 0
start = best_l = best_r = 0
cm.CM_INIT(arr, f"Kadane start cur={cur}", {"cur": cur, "best": best})
for i in range(1, n):
    cm.CM_COMPARE(arr, i, i, [], f"cur+{arr[i]}={cur+arr[i]} vs {arr[i]}", {"cur": cur, "best": best})
    if cur + arr[i] < arr[i]:
        cur = arr[i]; start = i
        cm.CM_MARK(arr, i, i, [], f"Restart at {i} (cur={cur})")
    else:
        cur += arr[i]
    if cur > best:
        best = cur; best_l = start; best_r = i
        cm.CM_SORTED(arr, list(range(best_l, best_r + 1)), f"New max sum={best} on [{best_l}..{best_r}]", {"best": best})
cm.CM_DONE(arr, list(range(best_l, best_r + 1)) if n > 0 else [], f"Max subarray sum = {best}", {"max_sum": best})
