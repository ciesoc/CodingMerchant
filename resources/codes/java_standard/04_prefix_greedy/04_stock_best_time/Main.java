import java.util.*;

public class Main {
    public static void main(String[] args) {
        int[] arr = CMTracer.readInput(new int[]{7, 1, 5, 3, 6, 4, 9, 2});
        int n = arr.length;
        int minPrice = n > 0 ? arr[0] : 0, minIdx = 0, maxProfit = 0, buyIdx = 0, sellIdx = 0;
        CMTracer.CM_INIT(arr, "Best Time to Buy & Sell Stock");
        for (int i = 1; i < n; i++) {
            int profit = arr[i] - minPrice;
            CMTracer.CM_COMPARE(arr, minIdx, i, null, "Day " + i + " profit=" + profit);
            if (arr[i] < minPrice) {
                minPrice = arr[i]; minIdx = i;
                CMTracer.CM_MARK(arr, i, i, null, "Lower price " + minPrice);
            } else if (profit > maxProfit) {
                maxProfit = profit; buyIdx = minIdx; sellIdx = i;
                CMTracer.CM_SORTED(arr, Arrays.asList(buyIdx, sellIdx), "Max profit=" + maxProfit);
            }
        }
        CMTracer.CM_DONE(arr, maxProfit > 0 ? Arrays.asList(buyIdx, sellIdx) : null, "Max Profit = " + maxProfit);
    }
}
