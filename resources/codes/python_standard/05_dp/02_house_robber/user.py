def rob(nums):
    if len(nums) == 1: return nums[0]
    dp = list(nums)
    dp[1] = max(nums[0], nums[1])
    for i in range(2, len(nums)):
        take, skip = dp[i - 2] + nums[i], dp[i - 1]
        dp[i] = max(take, skip)
    return dp[-1]
