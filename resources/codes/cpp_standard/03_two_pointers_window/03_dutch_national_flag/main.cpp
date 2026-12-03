#include <algorithm>
#include <vector>
#include "cm_tracer.h"

int main() {
    std::vector<int> arr = cm::read_input({2, 0, 2, 1, 1, 0, 2, 1, 0});
    int n = static_cast<int>(arr.size());
    int pivotVal = 1;
    bool only012 = true;
    for (int v : arr) if (v < 0 || v > 2) only012 = false;
    if (!only012 && n > 0) {
        std::vector<int> cp = arr;
        std::sort(cp.begin(), cp.end());
        pivotVal = cp[n / 2];
    }
    CM_INIT(arr, "Dutch National Flag 3-Way Partition");
    int lo = 0, mid = 0, hi = n - 1;
    while (mid <= hi) {
        CM_COMPARE(arr, mid, mid, {}, "Inspect arr[mid]");
        if (arr[mid] < pivotVal) {
            if (lo != mid) {
                std::swap(arr[lo], arr[mid]);
                CM_SWAP(arr, lo, mid, {}, "Move < mid to left zone");
            }
            ++lo; ++mid;
        } else if (arr[mid] == pivotVal) {
            CM_MARK(arr, mid, mid, {}, "Keep == mid in middle");
            ++mid;
        } else {
            if (mid != hi) {
                std::swap(arr[mid], arr[hi]);
                CM_SWAP(arr, mid, hi, {}, "Move > mid to right zone");
            }
            --hi;
        }
    }
    std::vector<int> all(n);
    for (int i = 0; i < n; ++i) all[i] = i;
    CM_DONE(arr, all, "3-Way Partition complete");
    return 0;
}
