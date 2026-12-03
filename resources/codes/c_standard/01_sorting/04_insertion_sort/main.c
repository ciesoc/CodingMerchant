#include "cm_tracer.h"

int main(void) {
    int fb[] = {12, 11, 13, 5, 6, 20, 3};
    int arr[64];
    int n = cm_read_input(arr, 64, fb, 7);
    int sorted[64] = {0}, ns = 1;
    CM_INIT(arr, n, "Initialized Insertion Sort");
    for (int i = 1; i < n; ++i) {
        int key = arr[i], j = i - 1;
        CM_MARK(arr, n, i, i, sorted, ns, "Pick key element");
        while (j >= 0 && arr[j] > key) {
            CM_COMPARE(arr, n, j, j + 1, sorted, ns, "Shift right check");
            arr[j + 1] = arr[j];
            CM_SET(arr, n, j + 1, sorted, ns, "Shift right");
            --j;
        }
        arr[j + 1] = key;
        sorted[ns++] = i;
        CM_SET(arr, n, j + 1, sorted, ns, "Insert key");
    }
    CM_DONE(arr, n, sorted, ns, "Insertion Sort completed");
    return 0;
}
