#include <algorithm>
#include <vector>
#include "cm_tracer.h"

int main() {
    std::vector<int> arr = cm::read_input({2, 7, 11, 15, 19, 24, 30});
    std::sort(arr.begin(), arr.end());
    int n = static_cast<int>(arr.size());
    int target = n >= 4 ? (arr[1] + arr[n - 2]) : (n >= 2 ? arr[0] + arr[n - 1] : 0);
    CM_INIT(arr, "Two Sum on sorted array");
    int l = 0, r = n - 1;
    std::vector<int> ans;
    while (l < r) {
        int sum = arr[l] + arr[r];
        CM_COMPARE(arr, l, r, {}, "Compare arr[l] + arr[r] with target");
        if (sum == target) {
            ans = {l, r};
            CM_SORTED(arr, ans, "Matched target pair");
            break;
        } else if (sum < target) {
            ++l;
            CM_MARK(arr, l, l, {}, "Sum too small -> advance left");
        } else {
            --r;
            CM_MARK(arr, r, r, {}, "Sum too large -> shrink right");
        }
    }
    CM_DONE(arr, ans, "Two Sum complete");
    return 0;
}
