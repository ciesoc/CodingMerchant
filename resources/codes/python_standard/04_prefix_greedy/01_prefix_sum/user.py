def build_prefix_sum(arr):
    for i in range(1, len(arr)):
        prev, cur = arr[i - 1], arr[i]
        arr[i] = prev + cur
    return arr
