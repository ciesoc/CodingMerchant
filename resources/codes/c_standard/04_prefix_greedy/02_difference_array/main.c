#include "cm_tracer.h"

int main(void) {
    int fb[] = {10, 12, 15, 11, 18, 20, 14};
    int orig[64], arr[64], diff[64], sorted[64], ns = 0;
    int n = cm_read_input(orig, 64, fb, 7);
    for (int i = 0; i < n; ++i) arr[i] = orig[i];
    CM_INIT(arr, n, "Difference array range add (+10 on [1..n-2])");
    if (n > 0) diff[0] = orig[0];
    for (int i = 1; i < n; ++i) {
        diff[i] = orig[i] - orig[i - 1];
        arr[i] = diff[i];
        CM_SET(arr, n, i, NULL, 0, "Build diff[i]");
    }
    int l = 1, r = n - 2, delta = 10;
    if (l <= r && l >= 0 && r < n) {
        diff[l] += delta; arr[l] = diff[l];
        CM_MARK(arr, n, l, l, NULL, 0, "diff[l] += delta");
        if (r + 1 < n) {
            diff[r + 1] -= delta; arr[r + 1] = diff[r + 1];
            CM_MARK(arr, n, r + 1, r + 1, NULL, 0, "diff[r+1] -= delta");
        }
    }
    if (n > 0) { arr[0] = diff[0]; sorted[ns++] = 0; }
    for (int i = 1; i < n; ++i) {
        arr[i] = arr[i - 1] + diff[i];
        sorted[ns++] = i;
        CM_SET(arr, n, i, sorted, ns, "Reconstruct arr[i]");
    }
    CM_DONE(arr, n, sorted, ns, "Difference array complete");
    return 0;
}
