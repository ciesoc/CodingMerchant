#include <vector>
#include "cm_tracer.h"

int main() {
    std::vector<int> arr = cm::read_input({35, 33, 42, 10, 14, 19, 27, 44});
    int n = static_cast<int>(arr.size());
    std::vector<int> sorted;
    CM_INIT(arr, "Initialized Shell Sort");
    for (int gap = n / 2; gap > 0; gap /= 2) {
        CM_MARK(arr, gap, gap, sorted, "Start pass with shrinking gap");
        for (int i = gap; i < n; ++i) {
            int temp = arr[i], j = i;
            while (j >= gap) {
                CM_COMPARE(arr, j - gap, j, sorted, "Gap comparison");
                if (arr[j - gap] > temp) {
                    arr[j] = arr[j - gap];
                    CM_SET(arr, j, sorted, "Shift by gap");
                    j -= gap;
                } else break;
            }
            arr[j] = temp;
            CM_SET(arr, j, sorted, "Place element");
        }
    }
    for (int i = 0; i < n; ++i) sorted.push_back(i);
    CM_DONE(arr, sorted, "Shell Sort completed");
    return 0;
}
