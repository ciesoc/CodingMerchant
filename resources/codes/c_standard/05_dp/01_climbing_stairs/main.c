#include "cm_tracer.h"

int main(void) {
    int fb[] = {1, 1, 0, 0, 0, 0, 0, 0};
    int in[64], arr[64], sorted[64];
    int n = cm_read_input(in, 64, fb, 8);
    if (n < 5) n = 7;
    if (n > 12) n = 12;
    for (int i = 0; i < n; ++i) arr[i] = 0;
    arr[0] = 1; arr[1] = 1;
    sorted[0] = 0; sorted[1] = 1;
    int ns = 2;
    CM_INIT(arr, n, "Climbing Stairs DP initialized");
    for (int i = 2; i < n; ++i) {
        CM_COMPARE(arr, n, i - 1, i - 2, sorted, ns, "dp[i-1] + dp[i-2]");
        arr[i] = arr[i - 1] + arr[i - 2];
        sorted[ns++] = i;
        CM_SET(arr, n, i, sorted, ns, "Set dp[i]");
    }
    CM_DONE(arr, n, sorted, ns, "Climbing Stairs DP complete");
    return 0;
}
