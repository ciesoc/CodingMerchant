#include "cm_tracer.h"

int main(void) {
    int fb[] = {170, 45, 75, 90, 802, 24, 2, 66};
    int arr[64], sorted[64];
    int n = cm_read_input(arr, 64, fb, 8);
    CM_INIT(arr, n, "Initialized Radix Sort");
    int maxV = arr[0];
    for (int i = 1; i < n; ++i) if (arr[i] > maxV) maxV = arr[i];
    for (int exp = 1; maxV / exp > 0; exp *= 10) {
        CM_MARK(arr, n, 0, -1, NULL, 0, "Digit pass");
        int out[64], cnt[10] = {0};
        for (int i = 0; i < n; ++i) {
            CM_COMPARE(arr, n, i, i, NULL, 0, "Bucket digit");
            cnt[(arr[i] / exp) % 10]++;
        }
        for (int d = 1; d < 10; ++d) cnt[d] += cnt[d - 1];
        for (int i = n - 1; i >= 0; --i) out[--cnt[(arr[i] / exp) % 10]] = arr[i];
        for (int i = 0; i < n; ++i) {
            arr[i] = out[i];
            CM_SET(arr, n, i, NULL, 0, "Write pass output");
        }
    }
    for (int i = 0; i < n; ++i) sorted[i] = i;
    CM_DONE(arr, n, sorted, n, "Radix Sort completed");
    return 0;
}
