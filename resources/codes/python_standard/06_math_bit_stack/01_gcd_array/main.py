import cm_tracer as cm

arr = cm.read_input([48, 36, 60, 24, 84, 18])
n = len(arr)
cm.CM_INIT(arr, "Euclidean GCD Reduction")
cur = abs(arr[0]) if n > 0 else 0
sorted_idx = [0] if n > 0 else []
for i in range(1, n):
    a, b = cur, abs(arr[i])
    cm.CM_COMPARE(arr, i - 1, i, sorted_idx, f"gcd({a}, {b})")
    while b:
        a, b = b, a % b
    cur = a
    arr[i] = cur
    sorted_idx.append(i)
    cm.CM_SET(arr, i, sorted_idx, f"Prefix gcd = {cur}")
cm.CM_DONE(arr, list(range(n)), f"Array GCD = {cur}")
