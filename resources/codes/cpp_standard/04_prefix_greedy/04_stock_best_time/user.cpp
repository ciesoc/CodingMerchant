#include <algorithm>
#include <vector>

int maxProfit(const std::vector<int>& prices) {
    int minPrice = prices[0], best = 0;
    for (int i = 1; i < static_cast<int>(prices.size()); ++i) {
        int profit = prices[i] - minPrice;
        if (prices[i] < minPrice) {
            minPrice = prices[i];
        } else if (profit > best) {
            best = profit;
        }
    }
    return best;
}
