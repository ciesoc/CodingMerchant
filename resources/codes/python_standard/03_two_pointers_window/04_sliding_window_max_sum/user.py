def max_window_sum(arr, k=3):
    n = len(arr)
    win_sum = sum(arr[:k])
    best = win_sum
    for i in range(k, n):
        win_sum += arr[i] - arr[i - k]
        if win_sum > best:
            best = win_sum
    return best
