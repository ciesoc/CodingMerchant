#include "cm_tracer.h"

int main(void) {
    int fb[] = {2, 0, 2, 1, 1, 0, 2, 1, 0};
    int arr[64], sorted[64];
    int n = cm_read_input(arr, 64, fb, 9);
    int pivotVal = 1, only012 = 1;
    for (int i = 0; i < n; ++i) if (arr[i] < 0 || arr[i] > 2) only012 = 0;
    if (!only012 && n > 0) pivotVal = arr[n / 2];
    CM_INIT(arr, n, "Dutch National Flag 3-Way Partition");
    int lo = 0, mid = 0, hi = n - 1;
    while (mid <= hi) {
        CM_COMPARE(arr, n, mid, mid, NULL, 0, "Inspect arr[mid]");
        if (arr[mid] < pivotVal) {
            if (lo != mid) {
                int t = arr[lo]; arr[lo] = arr[mid]; arr[mid] = t;
                CM_SWAP(arr, n, lo, mid, NULL, 0, "Swap to left zone");
            }
            ++lo; ++mid;
        } else if (arr[mid] == pivotVal) {
            CM_MARK(arr, n, mid, mid, NULL, 0, "Keep in middle");
            ++mid;
        } else {
            if (mid != hi) {
                int t = arr[mid]; arr[mid] = arr[hi]; arr[hi] = t;
                CM_SWAP(arr, n, mid, hi, NULL, 0, "Swap to right zone");
            }
            --hi;
        }
    }
    for (int i = 0; i < n; ++i) sorted[i] = i;
    CM_DONE(arr, n, sorted, n, "3-Way Partition complete");
    return 0;
}
