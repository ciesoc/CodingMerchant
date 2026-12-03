#include <stdbool.h>
#include "cm_tracer.h"

int main(void) {
    int fb[] = {2, 3, 1, 1, 4, 2, 1};
    int arr[64], reached[64], nr = 0;
    int n = cm_read_input(arr, 64, fb, 7);
    CM_INIT(arr, n, "Jump Game Greedy Reachability");
    int farthest = 0;
    bool ok = true;
    for (int i = 0; i < n; ++i) {
        CM_COMPARE(arr, n, i, i, reached, nr, "Check reachability at i");
        if (i > farthest) {
            ok = false;
            CM_MARK(arr, n, i, farthest, reached, nr, "Unreachable index");
            break;
        }
        reached[nr++] = i;
        if (i + arr[i] > farthest) {
            farthest = i + arr[i];
            if (farthest >= n) farthest = n - 1;
            CM_MARK(arr, n, farthest, farthest, reached, nr, "Extended farthest reach");
        }
    }
    if (ok) { for (int i = 0; i < n; ++i) reached[i] = i; nr = n; }
    CM_DONE(arr, n, reached, nr, "Jump Game complete");
    return 0;
}
