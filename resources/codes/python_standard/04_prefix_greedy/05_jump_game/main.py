import cm_tracer as cm

arr = cm.read_input([2, 3, 1, 1, 4, 2, 1])
n = len(arr)
cm.CM_INIT(arr, "Jump Game Greedy Reachability")
farthest = 0
reached = []
ok = True
for i in range(n):
    cm.CM_COMPARE(arr, i, i, reached, f"At i={i}, jump={arr[i]}, farthest={farthest}", {"i": i, "farthest": farthest})
    if i > farthest:
        ok = False
        cm.CM_MARK(arr, i, farthest, reached, f"Cannot reach {i}")
        break
    reached.append(i)
    if i + arr[i] > farthest:
        farthest = min(n - 1, i + arr[i])
        cm.CM_MARK(arr, farthest, farthest, reached, f"Extend farthest to {farthest}")
cm.CM_DONE(arr, list(range(n)) if ok else reached, f"Reachable: {ok}", {"reachable": ok})
