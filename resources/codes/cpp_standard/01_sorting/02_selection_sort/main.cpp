#include <algorithm>
#include <vector>
#include "cm_tracer.h"

int main() {
    std::vector<int> arr = cm::read_input({29, 10, 14, 37, 13, 45, 8});
    int n = static_cast<int>(arr.size());
    std::vector<int> sorted;

    CM_INIT(arr, "Initialized array for Selection Sort");

    for (int i = 0; i < n - 1; ++i) {
        int min_idx = i;
        for (int j = i + 1; j < n; ++j) {
            CM_COMPARE(arr, min_idx, j, sorted,
                       "Compare min arr[" + std::to_string(min_idx) + "] with arr[" + std::to_string(j) + "]");
            if (arr[j] < arr[min_idx]) {
                min_idx = j;
                CM_MARK(arr, min_idx, min_idx, sorted,
                        "New minimum found at index " + std::to_string(min_idx));
            }
        }
        if (min_idx != i) {
            std::swap(arr[i], arr[min_idx]);
            CM_SWAP(arr, i, min_idx, sorted, "Swap minimum into position " + std::to_string(i));
        }
        sorted.push_back(i);
        CM_SORTED(arr, sorted, "Index " + std::to_string(i) + " locked");
    }
    if (n > 0) sorted.push_back(n - 1);
    CM_DONE(arr, sorted, "Selection Sort completed");
    return 0;
}
