#include <algorithm>
#include <vector>
#include "cm_tracer.h"

static void heapify(std::vector<int>& arr, int n, int root, const std::vector<int>& sorted) {
    int largest = root, l = 2 * root + 1, r = 2 * root + 2;
    if (l < n) {
        CM_COMPARE(arr, l, largest, sorted, "Compare left child");
        if (arr[l] > arr[largest]) largest = l;
    }
    if (r < n) {
        CM_COMPARE(arr, r, largest, sorted, "Compare right child");
        if (arr[r] > arr[largest]) largest = r;
    }
    if (largest != root) {
        std::swap(arr[root], arr[largest]);
        CM_SWAP(arr, root, largest, sorted, "Heapify swap");
        heapify(arr, n, largest, sorted);
    }
}

int main() {
    std::vector<int> arr = cm::read_input({19, 7, 15, 3, 25, 11, 2});
    int n = static_cast<int>(arr.size());
    std::vector<int> sorted;
    CM_INIT(arr, "Initialized Heap Sort");
    for (int i = n / 2 - 1; i >= 0; --i) heapify(arr, n, i, sorted);
    for (int i = n - 1; i > 0; --i) {
        std::swap(arr[0], arr[i]);
        CM_SWAP(arr, 0, i, sorted, "Extract max to end");
        sorted.push_back(i);
        CM_SORTED(arr, sorted, "Index finalized");
        heapify(arr, i, 0, sorted);
    }
    if (n > 0) sorted.push_back(0);
    CM_DONE(arr, sorted, "Heap Sort completed");
    return 0;
}
