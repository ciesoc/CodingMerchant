int maxProfit(const int prices[], int n) {
    int minPrice = prices[0], best = 0;
    for (int i = 1; i < n; ++i) {
        int profit = prices[i] - minPrice;
        if (prices[i] < minPrice) {
            minPrice = prices[i];
        } else if (profit > best) {
            best = profit;
        }
    }
    return best;
}
