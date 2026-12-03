#include <vector>

void buildPrefixSum(std::vector<int>& arr) {
    int n = static_cast<int>(arr.size());
    for (int i = 1; i < n; ++i) {
        int prev = arr[i - 1], cur = arr[i];
        arr[i] = prev + cur;
    }
}
