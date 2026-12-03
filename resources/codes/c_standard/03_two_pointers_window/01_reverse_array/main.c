#include "cm_tracer.h"

int main(void) {
    int fb[] = {10, 22, 35, 47, 58, 69, 81};
    int arr[64], sorted[64], ns = 0;
    int n = cm_read_input(arr, 64, fb, 7);
    CM_INIT(arr, n, "Two-pointer reverse initialized");
    int l = 0, r = n - 1;
    while (l < r) {
        CM_COMPARE(arr, n, l, r, sorted, ns, "Select symmetric pair");
        int t = arr[l]; arr[l] = arr[r]; arr[r] = t;
        sorted[ns++] = l; sorted[ns++] = r;
        CM_SWAP(arr, n, l, r, sorted, ns, "Swap arr[l] and arr[r]");
        ++l; --r;
    }
    for (int i = 0; i < n; ++i) sorted[i] = i;
    CM_DONE(arr, n, sorted, n, "Array reversed");
    return 0;
}
