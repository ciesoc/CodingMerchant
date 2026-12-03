#include "cm_tracer.h"

int main(void) {
    int fb[] = {35, 33, 42, 10, 14, 19, 27, 44};
    int arr[64];
    int n = cm_read_input(arr, 64, fb, 8);
    int sorted[64], ns = 0;
    CM_INIT(arr, n, "Initialized Shell Sort");
    for (int gap = n / 2; gap > 0; gap /= 2) {
        CM_MARK(arr, n, gap, gap, sorted, ns, "New gap pass");
        for (int i = gap; i < n; ++i) {
            int temp = arr[i], j = i;
            while (j >= gap) {
                CM_COMPARE(arr, n, j - gap, j, sorted, ns, "Gap compare");
                if (arr[j - gap] > temp) {
                    arr[j] = arr[j - gap];
                    CM_SET(arr, n, j, sorted, ns, "Shift right by gap");
                    j -= gap;
                } else break;
            }
            arr[j] = temp;
            CM_SET(arr, n, j, sorted, ns, "Insert element");
        }
    }
    for (int i = 0; i < n; ++i) sorted[ns++] = i;
    CM_DONE(arr, n, sorted, ns, "Shell Sort completed");
    return 0;
}
