#include <vector>
#include "cm_tracer.h"

int main() {
    std::vector<int> arr = cm::read_input({-2, 1, -3, 4, -1, 2, 1, -5, 4});
    int n = static_cast<int>(arr.size());
    int cur = n > 0 ? arr[0] : 0, best = cur, start = 0, bestL = 0, bestR = 0;
    CM_INIT(arr, "Kadane's Max Subarray initialized");
    for (int i = 1; i < n; ++i) {
        CM_COMPARE(arr, i, i, {}, "Compare extend vs restart");
        if (cur + arr[i] < arr[i]) {
            cur = arr[i];
            start = i;
            CM_MARK(arr, i, i, {}, "Restart subarray at i");
        } else {
            cur += arr[i];
        }
        if (cur > best) {
            best = cur;
            bestL = start; bestR = i;
            std::vector<int> sub;
            for (int k = bestL; k <= bestR; ++k) sub.push_back(k);
            CM_SORTED(arr, sub, "New maximum subarray");
        }
    }
    std::vector<int> opt;
    for (int k = bestL; k <= bestR && k < n; ++k) opt.push_back(k);
    CM_DONE(arr, opt, "Kadane complete");
    return 0;
}
