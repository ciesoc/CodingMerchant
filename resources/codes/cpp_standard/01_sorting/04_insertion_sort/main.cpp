#include <vector>
#include "cm_tracer.h"

int main() {
    std::vector<int> arr = cm::read_input({12, 11, 13, 5, 6, 20, 3});
    int n = static_cast<int>(arr.size());
    std::vector<int> sorted = {0};
    CM_INIT(arr, "Initialized Insertion Sort");
    for (int i = 1; i < n; ++i) {
        int key = arr[i], j = i - 1;
        CM_MARK(arr, i, i, sorted, "Pick key element");
        while (j >= 0 && arr[j] > key) {
            CM_COMPARE(arr, j, j + 1, sorted, "Compare key with sorted prefix");
            arr[j + 1] = arr[j];
            CM_SET(arr, j + 1, sorted, "Shift element right");
            --j;
        }
        arr[j + 1] = key;
        sorted.push_back(i);
        CM_SET(arr, j + 1, sorted, "Insert key");
    }
    CM_DONE(arr, sorted, "Insertion Sort completed");
    return 0;
}
