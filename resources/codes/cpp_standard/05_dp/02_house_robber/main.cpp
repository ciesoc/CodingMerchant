#include <algorithm>
#include <vector>
#include "cm_tracer.h"

int main() {
    std::vector<int> nums = cm::read_input({2, 7, 9, 3, 1, 8, 4});
    int n = static_cast<int>(nums.size());
    std::vector<int> arr = nums;
    CM_INIT(arr, "House Robber DP initialized");
    std::vector<int> sorted;
    if (n > 0) sorted.push_back(0);
    if (n > 1) {
        if (nums[1] < nums[0]) {
            arr[1] = nums[0];
            CM_SET(arr, 1, sorted, "dp[1] = max(nums[0], nums[1])");
        }
        sorted.push_back(1);
    }
    for (int i = 2; i < n; ++i) {
        int take = arr[i - 2] + nums[i], skip = arr[i - 1];
        CM_COMPARE(arr, i - 2, i - 1, sorted, "Compare take vs skip");
        arr[i] = std::max(take, skip);
        sorted.push_back(i);
        CM_SET(arr, i, sorted, "Update dp[i]");
    }
    CM_DONE(arr, sorted, "House Robber DP complete");
    return 0;
}
