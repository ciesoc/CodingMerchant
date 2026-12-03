#include <algorithm>
#include <vector>
#include "cm_tracer.h"

static void qsort_trace(std::vector<int>& arr, int lo, int hi, std::vector<int>& sorted) {
    if (lo >= hi) {
        if (lo == hi && lo >= 0) sorted.push_back(lo);
        return;
    }
    int pivot = arr[hi], i = lo;
    CM_MARK(arr, hi, hi, sorted, "Choose pivot");
    for (int j = lo; j < hi; ++j) {
        CM_COMPARE(arr, j, hi, sorted, "Compare with pivot");
        if (arr[j] < pivot) {
            if (i != j) {
                std::swap(arr[i], arr[j]);
                CM_SWAP(arr, i, j, sorted, "Swap smaller element left");
            }
            ++i;
        }
    }
    if (i != hi) {
        std::swap(arr[i], arr[hi]);
        CM_SWAP(arr, i, hi, sorted, "Place pivot");
    }
    sorted.push_back(i);
    CM_SORTED(arr, sorted, "Pivot placed");
    qsort_trace(arr, lo, i - 1, sorted);
    qsort_trace(arr, i + 1, hi, sorted);
}

int main() {
    std::vector<int> arr = cm::read_input({38, 27, 43, 3, 9, 82, 10});
    std::vector<int> sorted;
    CM_INIT(arr, "Initialized Quick Sort");
    qsort_trace(arr, 0, static_cast<int>(arr.size()) - 1, sorted);
    CM_DONE(arr, sorted, "Quick Sort completed");
    return 0;
}
