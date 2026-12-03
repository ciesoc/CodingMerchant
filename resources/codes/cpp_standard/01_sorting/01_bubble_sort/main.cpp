#include <algorithm>
#include <iostream>
#include <vector>
#include "cm_tracer.h"

int main() {
    std::vector<int> arr = cm::read_input({64, 34, 25, 12, 22, 11, 90});
    int n = static_cast<int>(arr.size());
    std::vector<int> sorted;

    CM_INIT(arr, "Initialized array for Bubble Sort");

    for (int i = 0; i < n - 1; ++i) {
        bool swapped = false;
        for (int j = 0; j < n - 1 - i; ++j) {
            CM_COMPARE(arr, j, j + 1, sorted,
                       "Compare arr[" + std::to_string(j) + "]=" + std::to_string(arr[j]) +
                       " and arr[" + std::to_string(j + 1) + "]=" + std::to_string(arr[j + 1]));
            if (arr[j] > arr[j + 1]) {
                std::swap(arr[j], arr[j + 1]);
                swapped = true;
                CM_SWAP(arr, j, j + 1, sorted,
                        "Swap arr[" + std::to_string(j) + "] <-> arr[" + std::to_string(j + 1) + "]");
            }
        }
        sorted.push_back(n - 1 - i);
        CM_SORTED(arr, sorted, "Pass " + std::to_string(i + 1) + " complete");
        if (!swapped) {
            for (int k = n - 2 - i; k >= 0; --k) {
                sorted.push_back(k);
            }
            break;
        }
    }

    if (n > 0 && static_cast<int>(sorted.size()) < n) {
        sorted.push_back(0);
    }
    CM_DONE(arr, sorted, "Bubble Sort completed");
    return 0;
}
