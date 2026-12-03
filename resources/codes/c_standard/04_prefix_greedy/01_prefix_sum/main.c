#include "cm_tracer.h"

int main(void) {
    int fb[] = {3, 6, 2, 8, 5, 1, 7};
    int arr[64], sorted[64], ns = 0;
    int n = cm_read_input(arr, 64, fb, 7);
    if (n > 0) sorted[ns++] = 0;
    CM_INIT(arr, n, "Build In-Place Prefix Sum");
    for (int i = 1; i < n; ++i) {
        CM_COMPARE(arr, n, i - 1, i, sorted, ns, "Add arr[i-1] + arr[i]");
        arr[i] += arr[i - 1];
        sorted[ns++] = i;
        CM_SET(arr, n, i, sorted, ns, "Updated prefix sum");
    }
    CM_DONE(arr, n, sorted, ns, "Prefix sum complete");
    return 0;
}
