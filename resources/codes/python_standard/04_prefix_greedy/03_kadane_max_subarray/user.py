def max_subarray(arr):
    cur = best = arr[0]
    for x in arr[1:]:
        if cur + x < x:
            cur = x
        else:
            cur += x
        if cur > best:
            best = cur
    return best
