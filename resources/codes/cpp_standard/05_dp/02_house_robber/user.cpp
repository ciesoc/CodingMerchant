#include <algorithm>
#include <vector>

int rob(const std::vector<int>& nums) {
    int n = static_cast<int>(nums.size());
    if (n == 1) return nums[0];
    std::vector<int> dp(n);
    dp[0] = nums[0];
    dp[1] = std::max(nums[0], nums[1]);
    for (int i = 2; i < n; ++i) {
        int take = dp[i - 2] + nums[i], skip = dp[i - 1];
        dp[i] = std::max(take, skip);
    }
    return dp[n - 1];
}
