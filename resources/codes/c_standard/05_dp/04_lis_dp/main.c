#include "cm_tracer.h"

int main(void) {
    int fb[] = {10, 9, 2, 5, 3, 7, 101, 18};
    int nums[64], dp[64], sorted[64];
    int n = cm_read_input(nums, 64, fb, 8);
    for (int i = 0; i < n; ++i) dp[i] = 1;
    CM_INIT(dp, n, "LIS DP initialized");
    for (int i = 1; i < n; ++i) {
        for (int j = 0; j < i; ++j) {
            CM_COMPARE(dp, n, j, i, NULL, 0, "Check nums[j] < nums[i]");
            if (nums[j] < nums[i] && dp[j] + 1 > dp[i]) {
                dp[i] = dp[j] + 1;
                CM_SET(dp, n, i, NULL, 0, "Extend dp[i]");
            }
        }
    }
    for (int i = 0; i < n; ++i) sorted[i] = i;
    CM_DONE(dp, n, sorted, n, "LIS DP complete");
    return 0;
}
