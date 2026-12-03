#include "cm_tracer.h"

static void qsort_trace(int arr[], int n, int lo, int hi, int sorted[], int *ns) {
    if (lo >= hi) {
        if (lo == hi && lo >= 0) sorted[(*ns)++] = lo;
        return;
    }
    int pivot = arr[hi], i = lo;
    CM_MARK(arr, n, hi, hi, sorted, *ns, "Choose pivot");
    for (int j = lo; j < hi; ++j) {
        CM_COMPARE(arr, n, j, hi, sorted, *ns, "Compare with pivot");
        if (arr[j] < pivot) {
            if (i != j) {
                int t = arr[i]; arr[i] = arr[j]; arr[j] = t;
                CM_SWAP(arr, n, i, j, sorted, *ns, "Swap smaller element");
            }
            ++i;
        }
    }
    if (i != hi) {
        int t = arr[i]; arr[i] = arr[hi]; arr[hi] = t;
        CM_SWAP(arr, n, i, hi, sorted, *ns, "Place pivot");
    }
    sorted[(*ns)++] = i;
    CM_SORTED(arr, n, sorted, *ns, "Pivot placed");
    qsort_trace(arr, n, lo, i - 1, sorted, ns);
    qsort_trace(arr, n, i + 1, hi, sorted, ns);
}

int main(void) {
    int fb[] = {38, 27, 43, 3, 9, 82, 10};
    int arr[64];
    int n = cm_read_input(arr, 64, fb, 7);
    int sorted[64], ns = 0;
    CM_INIT(arr, n, "Initialized Quick Sort");
    qsort_trace(arr, n, 0, n - 1, sorted, &ns);
    CM_DONE(arr, n, sorted, ns, "Quick Sort completed");
    return 0;
}
