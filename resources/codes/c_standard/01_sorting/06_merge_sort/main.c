#include "cm_tracer.h"

static void msort(int arr[], int n, int l, int r) {
    if (l >= r) return;
    int mid = l + (r - l) / 2;
    CM_MARK(arr, n, mid, mid, NULL, 0, "Split subarray");
    msort(arr, n, l, mid);
    msort(arr, n, mid + 1, r);
    int n1 = mid - l + 1, n2 = r - mid;
    int L[64], R[64];
    for (int i = 0; i < n1; ++i) L[i] = arr[l + i];
    for (int j = 0; j < n2; ++j) R[j] = arr[mid + 1 + j];
    int i = 0, j = 0, k = l;
    while (i < n1 && j < n2) {
        CM_COMPARE(arr, n, l + i, mid + 1 + j, NULL, 0, "Compare halves");
        arr[k] = (L[i] <= R[j]) ? L[i++] : R[j++];
        CM_SET(arr, n, k, NULL, 0, "Write merged");
        ++k;
    }
    while (i < n1) { arr[k] = L[i++]; CM_SET(arr, n, k++, NULL, 0, "Copy left tail"); }
    while (j < n2) { arr[k] = R[j++]; CM_SET(arr, n, k++, NULL, 0, "Copy right tail"); }
    CM_SORTED(arr, n, NULL, 0, "Subarray merged");
}

int main(void) {
    int fb[] = {38, 27, 43, 3, 9, 82, 10};
    int arr[64], sorted[64];
    int n = cm_read_input(arr, 64, fb, 7);
    for (int i = 0; i < n; ++i) sorted[i] = i;
    CM_INIT(arr, n, "Initialized Merge Sort");
    msort(arr, n, 0, n - 1);
    CM_DONE(arr, n, sorted, n, "Merge Sort completed");
    return 0;
}
