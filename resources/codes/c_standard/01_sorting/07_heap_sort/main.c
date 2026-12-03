#include "cm_tracer.h"

static void heapify(int arr[], int n, int size, int root, int sorted[], int ns) {
    int largest = root, l = 2 * root + 1, r = 2 * root + 2;
    if (l < size) {
        CM_COMPARE(arr, n, l, largest, sorted, ns, "Compare left child");
        if (arr[l] > arr[largest]) largest = l;
    }
    if (r < size) {
        CM_COMPARE(arr, n, r, largest, sorted, ns, "Compare right child");
        if (arr[r] > arr[largest]) largest = r;
    }
    if (largest != root) {
        int t = arr[root]; arr[root] = arr[largest]; arr[largest] = t;
        CM_SWAP(arr, n, root, largest, sorted, ns, "Heapify swap");
        heapify(arr, n, size, largest, sorted, ns);
    }
}

int main(void) {
    int fb[] = {19, 7, 15, 3, 25, 11, 2};
    int arr[64], sorted[64], ns = 0;
    int n = cm_read_input(arr, 64, fb, 7);
    CM_INIT(arr, n, "Initialized Heap Sort");
    for (int i = n / 2 - 1; i >= 0; --i) heapify(arr, n, n, i, sorted, ns);
    for (int i = n - 1; i > 0; --i) {
        int t = arr[0]; arr[0] = arr[i]; arr[i] = t;
        CM_SWAP(arr, n, 0, i, sorted, ns, "Extract max");
        sorted[ns++] = i;
        CM_SORTED(arr, n, sorted, ns, "Index sorted");
        heapify(arr, n, i, 0, sorted, ns);
    }
    if (n > 0) sorted[ns++] = 0;
    CM_DONE(arr, n, sorted, ns, "Heap Sort completed");
    return 0;
}
