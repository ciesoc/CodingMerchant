public class Solution {
    public static int maxProfit(int[] prices) {
        int minPrice = prices[0], best = 0;
        for (int i = 1; i < prices.length; i++) {
            int profit = prices[i] - minPrice;
            if (prices[i] < minPrice) {
                minPrice = prices[i];
            } else if (profit > best) {
                best = profit;
            }
        }
        return best;
    }
}
