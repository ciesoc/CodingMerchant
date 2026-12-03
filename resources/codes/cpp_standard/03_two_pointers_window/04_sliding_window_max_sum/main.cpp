#include <vector>
#include "cm_tracer.h"

int main() {
    std::vector<int> arr = cm::read_input({4, 2, 1, 7, 8, 1, 2, 8, 1, 0});
    int n = static_cast<int>(arr.size());
    int k = n < 3 ? n : 3;
    CM_INIT(arr, "Sliding Window Max Sum initialized");
    int winSum = 0, bestStart = 0;
    for (int i = 0; i < k; ++i) {
        winSum += arr[i];
        CM_MARK(arr, i, i, {}, "Accumulate initial window");
    }
    int best = winSum;
    for (int i = k; i < n; ++i) {
        winSum += arr[i] - arr[i - k];
        CM_COMPARE(arr, i - k + 1, i, {}, "Slide window right");
        if (winSum > best) {
            best = winSum;
            bestStart = i - k + 1;
            CM_MARK(arr, bestStart, bestStart, {}, "New maximum window found");
        }
    }
    std::vector<int> range;
    for (int w = bestStart; w < bestStart + k && w < n; ++w) range.push_back(w);
    CM_DONE(arr, range, "Sliding Window Max Sum complete");
    return 0;
}
