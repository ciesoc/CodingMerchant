#include "cm_tracer.h"

int main(void) {
    int fb[] = {29, 10, 14, 37, 13, 55, 8};
    int arr[64];
    int n = cm_read_input(arr, 64, fb, 7);
    int sorted[64], ns = 0;
    CM_INIT(arr, n, "Initialized Selection Sort");
    for (int i = 0; i < n - 1; ++i) {
        int min_idx = i;
        for (int j = i + 1; j < n; ++j) {
            CM_COMPARE(arr, n, min_idx, j, sorted, ns, "Compare with min_idx");
            if (arr[j] < arr[min_idx]) {
                min_idx = j;
                CM_MARK(arr, n, min_idx, min_idx, sorted, ns, "New minimum index");
            }
        }
        if (min_idx != i) {
            int tmp = arr[i]; arr[i] = arr[min_idx]; arr[min_idx] = tmp;
            CM_SWAP(arr, n, i, min_idx, sorted, ns, "Swap minimum");
        }
        sorted[ns++] = i;
        CM_SORTED(arr, n, sorted, ns, "Position sorted");
    }
    if (n > 0) sorted[ns++] = n - 1;
    CM_DONE(arr, n, sorted, ns, "Selection Sort completed");
    return 0;
}
