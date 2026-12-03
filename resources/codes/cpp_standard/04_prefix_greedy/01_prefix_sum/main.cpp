#include <vector>
#include "cm_tracer.h"

int main() {
    std::vector<int> arr = cm::read_input({3, 6, 2, 8, 5, 1, 7});
    int n = static_cast<int>(arr.size());
    std::vector<int> sorted;
    if (n > 0) sorted.push_back(0);
    CM_INIT(arr, "Build In-Place Prefix Sum");
    for (int i = 1; i < n; ++i) {
        CM_COMPARE(arr, i - 1, i, sorted, "Add arr[i-1] + arr[i]");
        arr[i] += arr[i - 1];
        sorted.push_back(i);
        CM_SET(arr, i, sorted, "Updated prefix sum arr[i]");
    }
    CM_DONE(arr, sorted, "Prefix sum complete");
    return 0;
}
