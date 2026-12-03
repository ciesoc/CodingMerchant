#include <algorithm>
#include <vector>
#include "cm_tracer.h"

int main() {
    std::vector<int> arr = cm::read_input({2, 5, 5, 5, 8, 12, 16, 23});
    std::sort(arr.begin(), arr.end());
    int n = static_cast<int>(arr.size());
    int target = n > 0 ? arr[n / 2] : 0;
    CM_INIT(arr, "Lower bound (first >= target)");
    int lo = 0, hi = n;
    while (lo < hi) {
        int mid = lo + (hi - lo) / 2;
        CM_COMPARE(arr, mid, mid, {}, "Check arr[mid] >= target");
        if (arr[mid] >= target) {
            hi = mid;
            CM_MARK(arr, mid, mid, {}, "Candidate found, hi = mid");
        } else {
            lo = mid + 1;
            CM_MARK(arr, mid, mid, {}, "Too small, lo = mid + 1");
        }
    }
    std::vector<int> fin;
    if (lo < n) fin.push_back(lo);
    CM_DONE(arr, fin, "Lower bound located");
    return 0;
}
