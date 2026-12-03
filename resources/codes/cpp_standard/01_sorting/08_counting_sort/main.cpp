#include <algorithm>
#include <vector>
#include "cm_tracer.h"

int main() {
    std::vector<int> arr = cm::read_input({4, 2, 2, 8, 3, 3, 1, 6});
    CM_INIT(arr, "Initialized Counting Sort");
    int minV = *std::min_element(arr.begin(), arr.end());
    int maxV = *std::max_element(arr.begin(), arr.end());
    std::vector<int> cnt(maxV - minV + 1, 0), sorted;
    for (int i = 0; i < static_cast<int>(arr.size()); ++i) {
        cnt[arr[i] - minV]++;
        CM_MARK(arr, i, i, sorted, "Count frequency");
    }
    int idx = 0;
    for (int i = 0; i < static_cast<int>(cnt.size()); ++i) {
        while (cnt[i]-- > 0) {
            arr[idx] = i + minV;
            sorted.push_back(idx);
            CM_SET(arr, idx, sorted, "Write sorted count value");
            ++idx;
        }
    }
    CM_DONE(arr, sorted, "Counting Sort completed");
    return 0;
}
