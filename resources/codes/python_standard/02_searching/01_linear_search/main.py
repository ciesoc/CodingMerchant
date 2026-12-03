import cm_tracer as cm

arr = cm.read_input([18, 42, 7, 25, 63, 14, 9])
n = len(arr)
target = arr[n - 2] if n > 2 else (arr[0] if n > 0 else 0)
cm.CM_INIT(arr, f"Linear search for target={target}", {"target": target})
found = -1
for i in range(n):
    cm.CM_COMPARE(arr, i, i, [], f"Check arr[{i}]={arr[i]} == {target}", {"i": i, "target": target})
    if arr[i] == target:
        found = i
        cm.CM_SORTED(arr, [i], f"Found target at index {i}", {"found": i})
        break
cm.CM_DONE(arr, [found] if found >= 0 else [], f"Linear search result = {found}", {"result": found})
