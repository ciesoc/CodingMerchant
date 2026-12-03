#include <vector>
#include "cm_tracer.h"

static void msort(std::vector<int>& arr, int l, int r) {
    if (l >= r) return;
    int mid = l + (r - l) / 2;
    CM_MARK(arr, mid, mid, {}, "Split subarray");
    msort(arr, l, mid);
    msort(arr, mid + 1, r);
    std::vector<int> left(arr.begin() + l, arr.begin() + mid + 1);
    std::vector<int> right(arr.begin() + mid + 1, arr.begin() + r + 1);
    int i = 0, j = 0, k = l;
    while (i < static_cast<int>(left.size()) && j < static_cast<int>(right.size())) {
        CM_COMPARE(arr, l + i, mid + 1 + j, {}, "Compare halves");
        arr[k] = (left[i] <= right[j]) ? left[i++] : right[j++];
        CM_SET(arr, k, {}, "Write merged element");
        ++k;
    }
    while (i < static_cast<int>(left.size())) { arr[k] = left[i++]; CM_SET(arr, k++, {}, "Copy left tail"); }
    while (j < static_cast<int>(right.size())) { arr[k] = right[j++]; CM_SET(arr, k++, {}, "Copy right tail"); }
    CM_SORTED(arr, {}, "Subarray merged");
}

int main() {
    std::vector<int> arr = cm::read_input({38, 27, 43, 3, 9, 82, 10});
    CM_INIT(arr, "Initialized Merge Sort");
    msort(arr, 0, static_cast<int>(arr.size()) - 1);
    std::vector<int> all;
    for (int i = 0; i < static_cast<int>(arr.size()); ++i) all.push_back(i);
    CM_DONE(arr, all, "Merge Sort completed");
    return 0;
}
