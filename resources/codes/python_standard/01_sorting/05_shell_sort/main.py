import cm_tracer as cm

arr = cm.read_input([35, 33, 42, 10, 14, 19, 27, 44])
n = len(arr)
cm.CM_INIT(arr, "Initialized Shell Sort")
gap = n // 2
while gap > 0:
    cm.CM_MARK(arr, gap, gap, [], f"Pass with gap={gap}")
    for i in range(gap, n):
        temp = arr[i]
        j = i
        while j >= gap:
            cm.CM_COMPARE(arr, j - gap, j, [], f"Gap={gap}: compare arr[{j-gap}] vs temp={temp}")
            if arr[j - gap] > temp:
                arr[j] = arr[j - gap]
                cm.CM_SET(arr, j, [], f"Shift arr[{j}]={arr[j]}")
                j -= gap
            else:
                break
        arr[j] = temp
        cm.CM_SET(arr, j, [], f"Place temp={temp} at {j}")
    gap //= 2
cm.CM_DONE(arr, list(range(n)), "Shell Sort completed")
