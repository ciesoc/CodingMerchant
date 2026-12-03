#include <algorithm>
#include <vector>

int maxWindowSum(const std::vector<int>& arr, int k = 3) {
    int n = static_cast<int>(arr.size());
    int winSum = 0;
    for (int i = 0; i < k && i < n; ++i) {
        winSum += arr[i];
    }
    int best = winSum;
    for (int i = k; i < n; ++i) {
        winSum += arr[i] - arr[i - k];
        best = std::max(best, winSum);
    }
    return best;
}
