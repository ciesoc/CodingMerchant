#include "cm_tracer.h"

int main(void) {
    int fb[] = {5, 14, 29, 48, 37, 21, 16, 8};
    int arr[64];
    int n = cm_read_input(arr, 64, fb, 8);
    CM_INIT(arr, n, "Binary search for peak element");
    int lo = 0, hi = n - 1;
    while (lo < hi) {
        int mid = lo + (hi - lo) / 2;
        CM_COMPARE(arr, n, mid, mid + 1, NULL, 0, "Compare slope");
        if (arr[mid] < arr[mid + 1]) {
            lo = mid + 1;
            CM_MARK(arr, n, lo, lo, NULL, 0, "Rising -> lo = mid + 1");
        } else {
            hi = mid;
            CM_MARK(arr, n, hi, hi, NULL, 0, "Falling -> hi = mid");
        }
    }
    int fin[1] = {lo};
    CM_DONE(arr, n, n > 0 ? fin : NULL, n > 0 ? 1 : 0, "Peak found");
    return 0;
}
