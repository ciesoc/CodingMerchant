import cm_tracer as cm

arr = cm.read_input([5, 1, 4, 2, 8, 0, 2])
left, right = 0, len(arr) - 1
sorted_idx = []
swapped = True
cm.CM_INIT(arr, "Initialized Cocktail Sort")
while swapped and left < right:
    swapped = False
    for i in range(left, right):
        cm.CM_COMPARE(arr, i, i + 1, sorted_idx, "Forward compare")
        if arr[i] > arr[i + 1]:
            arr[i], arr[i + 1] = arr[i + 1], arr[i]
            swapped = True
            cm.CM_SWAP(arr, i, i + 1, sorted_idx, "Forward swap")
    sorted_idx.append(right); right -= 1
    cm.CM_SORTED(arr, sorted_idx, "Right bound sorted")
    if not swapped: break
    swapped = False
    for i in range(right, left, -1):
        cm.CM_COMPARE(arr, i - 1, i, sorted_idx, "Backward compare")
        if arr[i - 1] > arr[i]:
            arr[i - 1], arr[i] = arr[i], arr[i - 1]
            swapped = True
            cm.CM_SWAP(arr, i - 1, i, sorted_idx, "Backward swap")
    sorted_idx.append(left); left += 1
    cm.CM_SORTED(arr, sorted_idx, "Left bound sorted")
cm.CM_DONE(arr, list(range(len(arr))), "Cocktail Sort completed")
