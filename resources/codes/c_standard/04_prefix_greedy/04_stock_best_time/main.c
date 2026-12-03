#include "cm_tracer.h"

int main(void) {
    int fb[] = {7, 1, 5, 3, 6, 4, 9, 2};
    int arr[64];
    int n = cm_read_input(arr, 64, fb, 8);
    int minPrice = n > 0 ? arr[0] : 0, minIdx = 0, maxProfit = 0, buyIdx = 0, sellIdx = 0;
    CM_INIT(arr, n, "Best Time to Buy & Sell Stock");
    for (int i = 1; i < n; ++i) {
        int profit = arr[i] - minPrice;
        CM_COMPARE(arr, n, minIdx, i, NULL, 0, "Check profit at day i");
        if (arr[i] < minPrice) {
            minPrice = arr[i]; minIdx = i;
            CM_MARK(arr, n, i, i, NULL, 0, "New min buy price");
        } else if (profit > maxProfit) {
            maxProfit = profit; buyIdx = minIdx; sellIdx = i;
            int pair[2] = {buyIdx, sellIdx};
            CM_SORTED(arr, n, pair, 2, "New max profit");
        }
    }
    if (maxProfit > 0) {
        int pair[2] = {buyIdx, sellIdx};
        CM_DONE(arr, n, pair, 2, "Stock analysis complete");
    } else {
        CM_DONE(arr, n, NULL, 0, "Stock analysis complete");
    }
    return 0;
}
