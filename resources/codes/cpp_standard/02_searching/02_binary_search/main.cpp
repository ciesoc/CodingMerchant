#include <algorithm>
#include <vector>
#include "cm_tracer.h"

int main() {
    std::vector<int> arr = cm::read_input({3, 9, 14, 21, 28, 35, 44, 57});
    std::sort(arr.begin(), arr.end());
    int n = static_cast<int>(arr.size());
    int target = n > 0 ? arr[(n * 2) / 3] : 0;
    CM_INIT(arr, "Sorted array for Binary Search");
    int lo = 0, hi = n - 1, found = -1;
    while (lo <= hi) {
        int mid = lo + (hi - lo) / 2;
        CM_COMPARE(arr, lo, mid, {}, "Compare arr[mid] with target");
        if (arr[mid] == target) {
            found = mid;
            CM_SORTED(arr, std::vector<int>{mid}, "Found target at mid");
            break;
        } else if (arr[mid] < target) {
            lo = mid + 1;
            CM_MARK(arr, mid, mid, {}, "Move left bound right");
        } else {
            hi = mid - 1;
            CM_MARK(arr, mid, mid, {}, "Move right bound left");
        }
    }
    std::vector<int> fin;
    if (found >= 0) fin.push_back(found);
    CM_DONE(arr, fin, "Binary Search complete");
    return 0;
}
