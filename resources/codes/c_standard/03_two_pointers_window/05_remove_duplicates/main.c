#include "cm_tracer.h"

int main(void) {
    int fb[] = {1, 1, 2, 2, 2, 5, 7, 7, 9};
    int arr[64], sorted[64], ns = 0;
    int n = cm_read_input(arr, 64, fb, 9);
    for (int i = 1; i < n; ++i) {
        int k = arr[i], j = i - 1;
        while (j >= 0 && arr[j] > k) { arr[j + 1] = arr[j]; --j; }
        arr[j + 1] = k;
    }
    if (n > 0) sorted[ns++] = 0;
    CM_INIT(arr, n, "Fast-slow deduplication initialized");
    int slow = 0;
    for (int fast = 1; fast < n; ++fast) {
        CM_COMPARE(arr, n, slow, fast, sorted, ns, "Compare slow vs fast");
        if (arr[fast] != arr[slow]) {
            arr[++slow] = arr[fast];
            sorted[ns++] = slow;
            CM_SET(arr, n, slow, sorted, ns, "Store unique element");
        }
    }
    CM_DONE(arr, n, sorted, ns, "Deduplication complete");
    return 0;
}
