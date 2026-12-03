def radix_sort(arr):
    if not arr: return arr
    max_v = max(arr)
    exp = 1
    while max_v // exp > 0:
        buckets = [[] for _ in range(10)]
        for v in arr:
            buckets[(v // exp) % 10].append(v)
        idx = 0
        for b in buckets:
            for v in b:
                arr[idx] = v
                idx += 1
        exp *= 10
    return arr
