#include <vector>

int linearSearch(const std::vector<int>& arr, int target) {
    int n = static_cast<int>(arr.size());
    for (int i = 0; i < n; ++i) {
        if (arr[i] == target) {
            return i;
        }
    }
    return -1;
}
