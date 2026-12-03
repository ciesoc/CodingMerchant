#include "cm_tracer.h"

int main(void) {
    int fb[] = {3, 9, 14, 21, 28, 35, 44, 57};
    int arr[64];
    int n = cm_read_input(arr, 64, fb, 8);
    for (int i = 1; i < n; ++i) {
        int k = arr[i], j = i - 1;
        while (j >= 0 && arr[j] > k) { arr[j + 1] = arr[j]; --j; }
        arr[j + 1] = k;
    }
    int target = n > 0 ? arr[(n * 2) / 3] : 0;
    CM_INIT(arr, n, "Sorted array for Binary Search");
    int lo = 0, hi = n - 1, found = -1;
    while (lo <= hi) {
        int mid = lo + (hi - lo) / 2;
        CM_COMPARE(arr, n, lo, mid, NULL, 0, "Compare arr[mid] with target");
        if (arr[mid] == target) {
            found = mid;
            int hit[1] = {mid};
            CM_SORTED(arr, n, hit, 1, "Found target");
            break;
        } else if (arr[mid] < target) {
            lo = mid + 1;
            CM_MARK(arr, n, mid, mid, NULL, 0, "lo = mid + 1");
        } else {
            hi = mid - 1;
            CM_MARK(arr, n, mid, mid, NULL, 0, "hi = mid - 1");
        }
    }
    if (found >= 0) {
        int fin[1] = {found};
        CM_DONE(arr, n, fin, 1, "Binary Search complete");
    } else {
        CM_DONE(arr, n, NULL, 0, "Binary Search complete");
    }
    return 0;
}
