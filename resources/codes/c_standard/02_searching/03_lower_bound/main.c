#include "cm_tracer.h"

int main(void) {
    int fb[] = {2, 5, 5, 5, 8, 12, 16, 23};
    int arr[64];
    int n = cm_read_input(arr, 64, fb, 8);
    for (int i = 1; i < n; ++i) {
        int k = arr[i], j = i - 1;
        while (j >= 0 && arr[j] > k) { arr[j + 1] = arr[j]; --j; }
        arr[j + 1] = k;
    }
    int target = n > 0 ? arr[n / 2] : 0;
    CM_INIT(arr, n, "Lower bound (first >= target)");
    int lo = 0, hi = n;
    while (lo < hi) {
        int mid = lo + (hi - lo) / 2;
        CM_COMPARE(arr, n, mid, mid, NULL, 0, "Check arr[mid] >= target");
        if (arr[mid] >= target) {
            hi = mid;
            CM_MARK(arr, n, mid, mid, NULL, 0, "hi = mid");
        } else {
            lo = mid + 1;
            CM_MARK(arr, n, mid, mid, NULL, 0, "lo = mid + 1");
        }
    }
    if (lo < n) {
        int fin[1] = {lo};
        CM_DONE(arr, n, fin, 1, "Lower bound complete");
    } else {
        CM_DONE(arr, n, NULL, 0, "Lower bound complete");
    }
    return 0;
}
