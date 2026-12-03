#include <vector>
#include "cm_tracer.h"

int main() {
    std::vector<int> arr = cm::read_input({7, 1, 5, 3, 6, 4, 9, 2});
    int n = static_cast<int>(arr.size());
    int minPrice = n > 0 ? arr[0] : 0, minIdx = 0, maxProfit = 0, buyIdx = 0, sellIdx = 0;
    CM_INIT(arr, "Best Time to Buy & Sell Stock");
    for (int i = 1; i < n; ++i) {
        int profit = arr[i] - minPrice;
        CM_COMPARE(arr, minIdx, i, {}, "Check selling on day i");
        if (arr[i] < minPrice) {
            minPrice = arr[i]; minIdx = i;
            CM_MARK(arr, i, i, {}, "Lower buy price found");
        } else if (profit > maxProfit) {
            maxProfit = profit; buyIdx = minIdx; sellIdx = i;
            CM_SORTED(arr, (std::vector<int>{buyIdx, sellIdx}), "New max profit");
        }
    }
    std::vector<int> fin;
    if (maxProfit > 0) fin = {buyIdx, sellIdx};
    CM_DONE(arr, fin, "Stock analysis complete");
    return 0;
}
