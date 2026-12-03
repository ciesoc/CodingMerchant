def counting_sort(arr):
    if not arr: return arr
    min_v, max_v = min(arr), max(arr)
    cnt = [0] * (max_v - min_v + 1)
    for v in arr:
        cnt[v - min_v] += 1
    idx = 0
    for offset, c in enumerate(cnt):
        for _ in range(c):
            arr[idx] = offset + min_v
            idx += 1
    return arr
