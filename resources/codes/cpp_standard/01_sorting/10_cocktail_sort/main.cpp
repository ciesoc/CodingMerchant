#include <algorithm>
#include <vector>
#include "cm_tracer.h"

int main() {
    std::vector<int> arr = cm::read_input({5, 1, 4, 2, 8, 0, 2});
    int left = 0, right = static_cast<int>(arr.size()) - 1;
    std::vector<int> sorted;
    bool swapped = true;
    CM_INIT(arr, "Initialized Cocktail Shaker Sort");
    while (swapped && left < right) {
        swapped = false;
        for (int i = left; i < right; ++i) {
            CM_COMPARE(arr, i, i + 1, sorted, "Forward compare");
            if (arr[i] > arr[i + 1]) { std::swap(arr[i], arr[i + 1]); swapped = true; CM_SWAP(arr, i, i + 1, sorted, "Forward swap"); }
        }
        sorted.push_back(right--);
        CM_SORTED(arr, sorted, "Right bound sorted");
        if (!swapped) break;
        swapped = false;
        for (int i = right; i > left; --i) {
            CM_COMPARE(arr, i - 1, i, sorted, "Backward compare");
            if (arr[i - 1] > arr[i]) { std::swap(arr[i - 1], arr[i]); swapped = true; CM_SWAP(arr, i - 1, i, sorted, "Backward swap"); }
        }
        sorted.push_back(left++);
        CM_SORTED(arr, sorted, "Left bound sorted");
    }
    CM_DONE(arr, sorted, "Cocktail Sort completed");
    return 0;
}
