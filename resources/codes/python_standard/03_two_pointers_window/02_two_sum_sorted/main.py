import cm_tracer as cm

arr = sorted(cm.read_input([2, 7, 11, 15, 19, 24, 30]))
n = len(arr)
target = (arr[1] + arr[n - 2]) if n >= 4 else (arr[0] + arr[n - 1] if n >= 2 else 0)
cm.CM_INIT(arr, f"Two Sum Sorted (target={target})", {"target": target})
l, r, ans = 0, n - 1, []
while l < r:
    s = arr[l] + arr[r]
    cm.CM_COMPARE(arr, l, r, [], f"arr[{l}]+arr[{r}]={s} vs {target}", {"left": l, "right": r, "sum": s})
    if s == target:
        ans = [l, r]
        cm.CM_SORTED(arr, ans, f"Matched pair ({l}, {r})")
        break
    elif s < target:
        l += 1
        cm.CM_MARK(arr, l, l, [], f"Sum < target -> left={l}")
    else:
        r -= 1
        cm.CM_MARK(arr, r, r, [], f"Sum > target -> right={r}")
cm.CM_DONE(arr, ans, "Two Sum complete", {"pair": ans})
