#include "cm_tracer.h"

int main(void) {
    int fb[] = {18, 42, 7, 25, 63, 14, 9};
    int arr[64];
    int n = cm_read_input(arr, 64, fb, 7);
    int target = n > 2 ? arr[n - 2] : (n > 0 ? arr[0] : 0);
    CM_INIT(arr, n, "Linear search initialized");
    int found = -1;
    for (int i = 0; i < n; ++i) {
        CM_COMPARE(arr, n, i, i, NULL, 0, "Check arr[i] == target");
        if (arr[i] == target) {
            found = i;
            int hit[1] = {i};
            CM_SORTED(arr, n, hit, 1, "Target found");
            break;
        }
    }
    if (found >= 0) {
        int fin[1] = {found};
        CM_DONE(arr, n, fin, 1, "Linear search complete");
    } else {
        CM_DONE(arr, n, NULL, 0, "Linear search complete");
    }
    return 0;
}
