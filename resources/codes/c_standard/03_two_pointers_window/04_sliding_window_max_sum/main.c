#include "cm_tracer.h"

int main(void) {
    int fb[] = {4, 2, 1, 7, 8, 1, 2, 8, 1, 0};
    int arr[64], bestIdx[64];
    int n = cm_read_input(arr, 64, fb, 10);
    int k = n < 3 ? n : 3;
    CM_INIT(arr, n, "Sliding Window initialized");
    int winSum = 0, bestStart = 0;
    for (int i = 0; i < k; ++i) {
        winSum += arr[i];
        CM_MARK(arr, n, i, i, NULL, 0, "Build initial window");
    }
    int best = winSum;
    for (int i = k; i < n; ++i) {
        winSum += arr[i] - arr[i - k];
        CM_COMPARE(arr, n, i - k + 1, i, NULL, 0, "Slide window");
        if (winSum > best) {
            best = winSum;
            bestStart = i - k + 1;
            CM_MARK(arr, n, bestStart, bestStart, NULL, 0, "New best window");
        }
    }
    int nb = 0;
    for (int w = bestStart; w < bestStart + k && w < n; ++w) bestIdx[nb++] = w;
    CM_DONE(arr, n, bestIdx, nb, "Sliding Window complete");
    return 0;
}
