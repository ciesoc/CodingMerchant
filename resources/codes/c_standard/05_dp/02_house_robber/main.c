#include "cm_tracer.h"

int main(void) {
    int fb[] = {2, 7, 9, 3, 1, 8, 4};
    int nums[64], arr[64], sorted[64], ns = 0;
    int n = cm_read_input(nums, 64, fb, 7);
    for (int i = 0; i < n; ++i) arr[i] = nums[i];
    CM_INIT(arr, n, "House Robber DP initialized");
    if (n > 0) sorted[ns++] = 0;
    if (n > 1) {
        if (nums[1] < nums[0]) {
            arr[1] = nums[0];
            CM_SET(arr, n, 1, sorted, ns, "dp[1] = max(nums[0], nums[1])");
        }
        sorted[ns++] = 1;
    }
    for (int i = 2; i < n; ++i) {
        int take = arr[i - 2] + nums[i], skip = arr[i - 1];
        CM_COMPARE(arr, n, i - 2, i - 1, sorted, ns, "Compare take vs skip");
        arr[i] = take > skip ? take : skip;
        sorted[ns++] = i;
        CM_SET(arr, n, i, sorted, ns, "Set dp[i]");
    }
    CM_DONE(arr, n, sorted, ns, "House Robber DP complete");
    return 0;
}
