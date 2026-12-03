#include "cm_tracer.h"

int main(void) {
    int fb[] = {2, 7, 11, 15, 19, 24, 30};
    int arr[64];
    int n = cm_read_input(arr, 64, fb, 7);
    for (int i = 1; i < n; ++i) {
        int k = arr[i], j = i - 1;
        while (j >= 0 && arr[j] > k) { arr[j + 1] = arr[j]; --j; }
        arr[j + 1] = k;
    }
    int target = n >= 4 ? (arr[1] + arr[n - 2]) : (n >= 2 ? arr[0] + arr[n - 1] : 0);
    CM_INIT(arr, n, "Two Sum on sorted array");
    int l = 0, r = n - 1, ans[2], na = 0;
    while (l < r) {
        int sum = arr[l] + arr[r];
        CM_COMPARE(arr, n, l, r, NULL, 0, "Check arr[l] + arr[r]");
        if (sum == target) {
            ans[0] = l; ans[1] = r; na = 2;
            CM_SORTED(arr, n, ans, 2, "Matched target pair");
            break;
        } else if (sum < target) {
            ++l;
            CM_MARK(arr, n, l, l, NULL, 0, "l++");
        } else {
            --r;
            CM_MARK(arr, n, r, r, NULL, 0, "r--");
        }
    }
    CM_DONE(arr, n, ans, na, "Two Sum complete");
    return 0;
}
