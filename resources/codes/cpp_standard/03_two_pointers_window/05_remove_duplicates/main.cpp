#include <algorithm>
#include <vector>
#include "cm_tracer.h"

int main() {
    std::vector<int> arr = cm::read_input({1, 1, 2, 2, 2, 5, 7, 7, 9});
    std::sort(arr.begin(), arr.end());
    int n = static_cast<int>(arr.size());
    std::vector<int> sorted;
    if (n > 0) sorted.push_back(0);
    CM_INIT(arr, "Fast-slow deduplication initialized");
    int slow = 0;
    for (int fast = 1; fast < n; ++fast) {
        CM_COMPARE(arr, slow, fast, sorted, "Compare unique slow vs fast");
        if (arr[fast] != arr[slow]) {
            arr[++slow] = arr[fast];
            sorted.push_back(slow);
            CM_SET(arr, slow, sorted, "Copy unique element");
        }
    }
    CM_DONE(arr, sorted, "Deduplication complete");
    return 0;
}
