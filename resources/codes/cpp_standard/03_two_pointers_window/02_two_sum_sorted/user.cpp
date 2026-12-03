#include <utility>
#include <vector>

std::pair<int, int> twoSumSorted(const std::vector<int>& arr, int target) {
    int l = 0, r = static_cast<int>(arr.size()) - 1;
    while (l < r) {
        int sum = arr[l] + arr[r];
        if (sum == target) {
            return {l, r};
        } else if (sum < target) {
            ++l;
        } else {
            --r;
        }
    }
    return {-1, -1};
}
