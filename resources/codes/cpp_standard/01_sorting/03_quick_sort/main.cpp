#include <algorithm>
#include <vector>
#include "cm_tracer.h"

int partition(std::vector<int>& arr, int low, int high, std::vector<int>& sorted) {
    int pivot = arr[high];
    CM_MARK(arr, high, high, sorted, "Choose pivot arr[" + std::to_string(high) + "]=" + std::to_string(pivot));
    int i = low;
    for (int j = low; j < high; ++j) {
        CM_COMPARE(arr, j, high, sorted, "Compare arr[" + std::to_string(j) + "] with pivot " + std::to_string(pivot));
        if (arr[j] < pivot) {
            if (i != j) {
                std::swap(arr[i], arr[j]);
                CM_SWAP(arr, i, j, sorted, "Swap arr[" + std::to_string(i) + "] and arr[" + std::to_string(j) + "]");
            }
            ++i;
        }
    }
    if (i != high) {
        std::swap(arr[i], arr[high]);
        CM_SWAP(arr, i, high, sorted, "Place pivot at index " + std::to_string(i));
    }
    sorted.push_back(i);
    CM_SORTED(arr, sorted, "Pivot locked at index " + std::to_string(i));
    return i;
}

void quick_sort(std::vector<int>& arr, int low, int high, std::vector<int>& sorted) {
    if (low < high) {
        int p = partition(arr, low, high, sorted);
        quick_sort(arr, low, p - 1, sorted);
        quick_sort(arr, p + 1, high, sorted);
    } else if (low == high && low >= 0 && low < static_cast<int>(arr.size())) {
        sorted.push_back(low);
    }
}

int main() {
    std::vector<int> arr = cm::read_input({42, 17, 89, 23, 56, 11, 38, 70});
    std::vector<int> sorted;
    CM_INIT(arr, "Initialized array for Quick Sort");
    quick_sort(arr, 0, static_cast<int>(arr.size()) - 1, sorted);
    CM_DONE(arr, sorted, "Quick Sort completed");
    return 0;
}
