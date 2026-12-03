#include <algorithm>
#include <vector>
#include "cm_tracer.h"

int main() {
    std::vector<int> arr = cm::read_input({29, 10, 14, 37, 13, 55, 8});
    int n = static_cast<int>(arr.size());
    std::vector<int> sorted;
    CM_INIT(arr, "Initialized Selection Sort");
    for (int i = 0; i < n - 1; ++i) {
        int min_idx = i;
        for (int j = i + 1; j < n; ++j) {
            CM_COMPARE(arr, min_idx, j, sorted, "Compare candidate with arr[j]");
            if (arr[j] < arr[min_idx]) {
                min_idx = j;
                CM_MARK(arr, min_idx, min_idx, sorted, "Updated minimum index");
            }
        }
        if (min_idx != i) {
            std::swap(arr[i], arr[min_idx]);
            CM_SWAP(arr, i, min_idx, sorted, "Swap minimum to front");
        }
        sorted.push_back(i);
        CM_SORTED(arr, sorted, "Position sorted");
    }
    if (n > 0) sorted.push_back(n - 1);
    CM_DONE(arr, sorted, "Selection Sort completed");
    return 0;
}
