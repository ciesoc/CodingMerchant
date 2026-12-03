#include "cm_tracer.h"

int main(void) {
    int fb[] = {4, 2, 2, 8, 3, 3, 1, 6};
    int arr[64], sorted[64], ns = 0;
    int n = cm_read_input(arr, 64, fb, 8);
    CM_INIT(arr, n, "Initialized Counting Sort");
    int minV = arr[0], maxV = arr[0];
    for (int i = 0; i < n; ++i) {
        CM_COMPARE(arr, n, i, i, sorted, ns, "Scan min/max");
        if (arr[i] < minV) minV = arr[i];
        if (arr[i] > maxV) maxV = arr[i];
    }
    int cnt[512] = {0};
    for (int i = 0; i < n; ++i) {
        cnt[arr[i] - minV]++;
        CM_MARK(arr, n, i, i, sorted, ns, "Count element");
    }
    int idx = 0;
    for (int v = 0; v <= maxV - minV; ++v) {
        while (cnt[v]-- > 0) {
            arr[idx] = v + minV;
            sorted[ns++] = idx;
            CM_SET(arr, n, idx, sorted, ns, "Write back value");
            ++idx;
        }
    }
    CM_DONE(arr, n, sorted, ns, "Counting Sort completed");
    return 0;
}
