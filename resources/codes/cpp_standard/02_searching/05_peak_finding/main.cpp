#include <vector>
#include "cm_tracer.h"

int main() {
    std::vector<int> arr = cm::read_input({5, 14, 29, 48, 37, 21, 16, 8});
    int n = static_cast<int>(arr.size());
    CM_INIT(arr, "Binary search for local peak");
    int lo = 0, hi = n - 1;
    while (lo < hi) {
        int mid = lo + (hi - lo) / 2;
        CM_COMPARE(arr, mid, mid + 1, {}, "Compare slope arr[mid] vs arr[mid+1]");
        if (arr[mid] < arr[mid + 1]) {
            lo = mid + 1;
            CM_MARK(arr, lo, lo, {}, "Rising slope -> move right");
        } else {
            hi = mid;
            CM_MARK(arr, hi, hi, {}, "Falling slope -> move left");
        }
    }
    CM_DONE(arr, n > 0 ? std::vector<int>{lo} : std::vector<int>{}, "Peak element located");
    return 0;
}
