#include <algorithm>
#include <vector>
#include "cm_tracer.h"

int main() {
    std::vector<int> arr = cm::read_input({10, 22, 35, 47, 58, 69, 81});
    int n = static_cast<int>(arr.size());
    std::vector<int> sorted;
    CM_INIT(arr, "Two-pointer reverse initialized");
    int l = 0, r = n - 1;
    while (l < r) {
        CM_COMPARE(arr, l, r, sorted, "Select symmetric pair");
        std::swap(arr[l], arr[r]);
        sorted.push_back(l);
        sorted.push_back(r);
        CM_SWAP(arr, l, r, sorted, "Swap arr[l] and arr[r]");
        ++l; --r;
    }
    std::vector<int> all(n);
    for (int i = 0; i < n; ++i) all[i] = i;
    CM_DONE(arr, all, "Array reversed");
    return 0;
}
