#include <vector>
#include "cm_tracer.h"

int main() {
    std::vector<int> in = cm::read_input({1, 1, 0, 0, 0, 0, 0, 0});
    int n = static_cast<int>(in.size());
    if (n < 5) n = 7;
    if (n > 12) n = 12;
    std::vector<int> arr(n, 0);
    arr[0] = 1;
    if (n > 1) arr[1] = 1;
    std::vector<int> sorted = {0, 1};
    CM_INIT(arr, "Climbing Stairs DP initialized");
    for (int i = 2; i < n; ++i) {
        CM_COMPARE(arr, i - 1, i - 2, sorted, "Combine dp[i-1] + dp[i-2]");
        arr[i] = arr[i - 1] + arr[i - 2];
        sorted.push_back(i);
        CM_SET(arr, i, sorted, "Set dp[i]");
    }
    CM_DONE(arr, sorted, "Climbing Stairs DP complete");
    return 0;
}
