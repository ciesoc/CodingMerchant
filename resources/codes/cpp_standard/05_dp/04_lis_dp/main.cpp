#include <vector>
#include "cm_tracer.h"

int main() {
    std::vector<int> nums = cm::read_input({10, 9, 2, 5, 3, 7, 101, 18});
    int n = static_cast<int>(nums.size());
    std::vector<int> dp(n, 1);
    CM_INIT(dp, "LIS DP (bar = dp[i] length)");
    for (int i = 1; i < n; ++i) {
        for (int j = 0; j < i; ++j) {
            CM_COMPARE(dp, j, i, {}, "Check nums[j] < nums[i]");
            if (nums[j] < nums[i] && dp[j] + 1 > dp[i]) {
                dp[i] = dp[j] + 1;
                CM_SET(dp, i, {}, "Extend dp[i]");
            }
        }
    }
    std::vector<int> all(n);
    for (int i = 0; i < n; ++i) all[i] = i;
    CM_DONE(dp, all, "LIS DP complete");
    return 0;
}
