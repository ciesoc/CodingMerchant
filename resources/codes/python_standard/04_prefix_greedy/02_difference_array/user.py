def range_add(arr, l, r, delta):
    n = len(arr)
    diff = [arr[0]] + [arr[i] - arr[i - 1] for i in range(1, n)]
    diff[l] += delta
    if r + 1 < n:
        diff[r + 1] -= delta
    arr[0] = diff[0]
    for i in range(1, n):
        arr[i] = arr[i - 1] + diff[i]
    return arr
