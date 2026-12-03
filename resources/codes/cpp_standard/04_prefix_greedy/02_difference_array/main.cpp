#include <vector>
#include "cm_tracer.h"

int main() {
    std::vector<int> orig = cm::read_input({10, 12, 15, 11, 18, 20, 14});
    int n = static_cast<int>(orig.size());
    std::vector<int> arr = orig;
    std::vector<int> diff(n, 0);
    CM_INIT(arr, "Difference array range add (+10 on [1..n-2])");
    if (n > 0) diff[0] = orig[0];
    for (int i = 1; i < n; ++i) {
        diff[i] = orig[i] - orig[i - 1];
        arr[i] = diff[i];
        CM_SET(arr, i, {}, "Build diff[i]");
    }
    int l = 1, r = n - 2, delta = 10;
    if (l <= r && l >= 0 && r < n) {
        diff[l] += delta; arr[l] = diff[l];
        CM_MARK(arr, l, l, {}, "diff[l] += delta");
        if (r + 1 < n) {
            diff[r + 1] -= delta; arr[r + 1] = diff[r + 1];
            CM_MARK(arr, r + 1, r + 1, {}, "diff[r+1] -= delta");
        }
    }
    std::vector<int> sorted;
    if (n > 0) { arr[0] = diff[0]; sorted.push_back(0); }
    for (int i = 1; i < n; ++i) {
        arr[i] = arr[i - 1] + diff[i];
        sorted.push_back(i);
        CM_SET(arr, i, sorted, "Reconstruct via prefix sum");
    }
    CM_DONE(arr, sorted, "Difference array update complete");
    return 0;
}
