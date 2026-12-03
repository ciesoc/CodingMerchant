#include "cm_tracer.h"

int main(void) {
    int fb[] = {-2, 1, -3, 4, -1, 2, 1, -5, 4};
    int arr[64], sub[64];
    int n = cm_read_input(arr, 64, fb, 9);
    int cur = n > 0 ? arr[0] : 0, best = cur, start = 0, bestL = 0, bestR = 0;
    CM_INIT(arr, n, "Kadane's Algorithm initialized");
    for (int i = 1; i < n; ++i) {
        CM_COMPARE(arr, n, i, i, NULL, 0, "Compare extend vs restart");
        if (cur + arr[i] < arr[i]) {
            cur = arr[i]; start = i;
            CM_MARK(arr, n, i, i, NULL, 0, "Restart subarray");
        } else {
            cur += arr[i];
        }
        if (cur > best) {
            best = cur; bestL = start; bestR = i;
            int ns = 0;
            for (int k = bestL; k <= bestR; ++k) sub[ns++] = k;
            CM_SORTED(arr, n, sub, ns, "New best subarray");
        }
    }
    int no = 0;
    for (int k = bestL; k <= bestR && k < n; ++k) sub[no++] = k;
    CM_DONE(arr, n, sub, no, "Kadane complete");
    return 0;
}
