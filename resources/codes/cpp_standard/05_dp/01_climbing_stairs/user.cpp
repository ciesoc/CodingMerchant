#include <vector>

int climbStairs(int n) {
    std::vector<int> dp(n + 1, 1);
    for (int i = 2; i <= n; ++i) {
        int a = dp[i - 1], b = dp[i - 2];
        dp[i] = a + b;
    }
    return dp[n];
}
