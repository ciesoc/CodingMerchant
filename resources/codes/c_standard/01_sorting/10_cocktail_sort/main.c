#include <stdbool.h>
#include "cm_tracer.h"

int main(void) {
    int fb[] = {5, 1, 4, 2, 8, 0, 2};
    int arr[64], sorted[64], ns = 0;
    int n = cm_read_input(arr, 64, fb, 7);
    int left = 0, right = n - 1;
    bool swapped = true;
    CM_INIT(arr, n, "Initialized Cocktail Sort");
    while (swapped && left < right) {
        swapped = false;
        for (int i = left; i < right; ++i) {
            CM_COMPARE(arr, n, i, i + 1, sorted, ns, "Forward compare");
            if (arr[i] > arr[i + 1]) { int t = arr[i]; arr[i] = arr[i + 1]; arr[i + 1] = t; swapped = true; CM_SWAP(arr, n, i, i + 1, sorted, ns, "Forward swap"); }
        }
        sorted[ns++] = right--;
        CM_SORTED(arr, n, sorted, ns, "Right bound sorted");
        if (!swapped) break;
        swapped = false;
        for (int i = right; i > left; --i) {
            CM_COMPARE(arr, n, i - 1, i, sorted, ns, "Backward compare");
            if (arr[i - 1] > arr[i]) { int t = arr[i - 1]; arr[i - 1] = arr[i]; arr[i] = t; swapped = true; CM_SWAP(arr, n, i - 1, i, sorted, ns, "Backward swap"); }
        }
        sorted[ns++] = left++;
        CM_SORTED(arr, n, sorted, ns, "Left bound sorted");
    }
    CM_DONE(arr, n, sorted, ns, "Cocktail Sort completed");
    return 0;
}
