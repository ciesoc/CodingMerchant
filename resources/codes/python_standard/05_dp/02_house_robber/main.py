import cm_tracer as cm

nums = cm.read_input([2, 7, 9, 3, 1, 8, 4])
n = len(nums)
arr = list(nums)
cm.CM_INIT(arr, "House Robber DP: rob vs skip")
sorted_idx = [0] if n > 0 else []
if n > 1:
    if nums[1] < nums[0]:
        arr[1] = nums[0]
        cm.CM_SET(arr, 1, [0, 1], f"dp[1] = {arr[1]}")
    sorted_idx.append(1)
for i in range(2, n):
    take, skip = arr[i - 2] + nums[i], arr[i - 1]
    cm.CM_COMPARE(arr, i - 2, i - 1, sorted_idx, f"House {i}: take={take} vs skip={skip}")
    arr[i] = max(take, skip)
    sorted_idx.append(i)
    cm.CM_SET(arr, i, sorted_idx, f"dp[{i}] = {arr[i]}")
cm.CM_DONE(arr, list(range(n)), f"Max loot = {arr[-1] if n > 0 else 0}")
