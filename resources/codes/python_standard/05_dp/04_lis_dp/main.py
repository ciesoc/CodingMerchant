import cm_tracer as cm

nums = cm.read_input([10, 9, 2, 5, 3, 7, 101, 18])
n = len(nums)
dp = [1] * n
cm.CM_INIT(dp, "LIS DP: visualizing dp[i] lengths", {"nums": nums})
for i in range(1, n):
    for j in range(i):
        cm.CM_COMPARE(dp, j, i, [], f"nums[{j}]={nums[j]} < nums[{i}]={nums[i]}")
        if nums[j] < nums[i] and dp[j] + 1 > dp[i]:
            dp[i] = dp[j] + 1
            cm.CM_SET(dp, i, [], f"dp[{i}] = {dp[i]}")
cm.CM_DONE(dp, list(range(n)), f"LIS length = {max(dp) if dp else 0}")
