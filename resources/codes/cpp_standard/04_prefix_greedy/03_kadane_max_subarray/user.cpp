#include <algorithm>
#include <vector>

int maxSubArray(const std::vector<int>& arr) {
    int cur = arr[0], best = arr[0];
    for (int i = 1; i < static_cast<int>(arr.size()); ++i) {
        if (cur + arr[i] < arr[i]) {
            cur = arr[i];
        } else {
            cur += arr[i];
        }
        best = std::max(best, cur);
    }
    return best;
}
