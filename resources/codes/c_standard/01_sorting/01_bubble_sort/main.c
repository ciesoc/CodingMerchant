#include <stdbool.h>
#include "cm_tracer.h"

int main(void) {
    int fb[] = {64, 34, 25, 12, 22, 11, 90};
    int arr[64];
    int n = cm_read_input(arr, 64, fb, 7);
    int sorted[64], ns = 0;
    CM_INIT(arr, n, "Initialized array for Bubble Sort");
    for (int i = 0; i < n - 1; ++i) {
        bool swapped = false;
        for (int j = 0; j < n - 1 - i; ++j) {
            CM_COMPARE(arr, n, j, j + 1, sorted, ns, "Compare adjacent elements");
            if (arr[j] > arr[j + 1]) {
                int tmp = arr[j]; arr[j] = arr[j + 1]; arr[j + 1] = tmp;
                swapped = true;
                CM_SWAP(arr, n, j, j + 1, sorted, ns, "Swap adjacent elements");
            }
        }
        sorted[ns++] = n - 1 - i;
        CM_SORTED(arr, n, sorted, ns, "Pass complete");
        if (!swapped) break;
    }
    CM_DONE(arr, n, sorted, ns, "Bubble Sort completed");
    return 0;
}
