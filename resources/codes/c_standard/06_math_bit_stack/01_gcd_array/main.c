#include "cm_tracer.h"

int main(void) {
    int fb[] = {48, 36, 60, 24, 84, 18};
    int arr[64], sorted[64], ns = 0;
    int n = cm_read_input(arr, 64, fb, 6);
    CM_INIT(arr, n, "Euclidean GCD Reduction");
    int cur = n > 0 ? (arr[0] < 0 ? -arr[0] : arr[0]) : 0;
    if (n > 0) sorted[ns++] = 0;
    for (int i = 1; i < n; ++i) {
        int a = cur, b = arr[i] < 0 ? -arr[i] : arr[i];
        CM_COMPARE(arr, n, i - 1, i, sorted, ns, "Compute gcd(cur, arr[i])");
        while (b != 0) { int t = a % b; a = b; b = t; }
        cur = a;
        arr[i] = cur;
        sorted[ns++] = i;
        CM_SET(arr, n, i, sorted, ns, "Updated prefix GCD");
    }
    CM_DONE(arr, n, sorted, ns, "Array GCD complete");
    return 0;
}
