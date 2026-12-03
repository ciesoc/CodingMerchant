int rob(const int nums[], int n) {
    if (n == 1) return nums[0];
    int dp[64];
    dp[0] = nums[0];
    dp[1] = nums[0] > nums[1] ? nums[0] : nums[1];
    for (int i = 2; i < n; ++i) {
        int take = dp[i - 2] + nums[i], skip = dp[i - 1];
        dp[i] = take > skip ? take : skip;
    }
    return dp[n - 1];
}
