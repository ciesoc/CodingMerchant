#include <algorithm>
#include <vector>

int lengthOfLIS(const std::vector<int>& nums) {
    int n = static_cast<int>(nums.size()), best = 1;
    std::vector<int> dp(n, 1);
    for (int i = 1; i < n; ++i) {
        for (int j = 0; j < i; ++j) {
            if (nums[j] < nums[i] && dp[j] + 1 > dp[i]) {
                dp[i] = dp[j] + 1;
                best = std::max(best, dp[i]);
            }
        }
    }
    return best;
}
