#include <algorithm>
#include <vector>
#include "cm_tracer.h"

int main() {
    std::vector<int> arr = cm::read_input({170, 45, 75, 90, 802, 24, 2, 66});
    CM_INIT(arr, "Initialized LSD Radix Sort");
    int maxV = *std::max_element(arr.begin(), arr.end());
    for (int exp = 1; maxV / exp > 0; exp *= 10) {
        CM_MARK(arr, 0, -1, {}, "Digit pass");
        std::vector<std::vector<int>> b(10);
        for (int i = 0; i < static_cast<int>(arr.size()); ++i) {
            CM_COMPARE(arr, i, i, {}, "Assign bucket");
            b[(arr[i] / exp) % 10].push_back(arr[i]);
        }
        int idx = 0;
        for (int d = 0; d < 10; ++d) {
            for (int v : b[d]) {
                arr[idx] = v;
                CM_SET(arr, idx, {}, "Collect bucket element");
                ++idx;
            }
        }
    }
    std::vector<int> all;
    for (int i = 0; i < static_cast<int>(arr.size()); ++i) all.push_back(i);
    CM_DONE(arr, all, "Radix Sort completed");
    return 0;
}
