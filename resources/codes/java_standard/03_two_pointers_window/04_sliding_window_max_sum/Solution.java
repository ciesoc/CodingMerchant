public class Solution {
    public static int maxWindowSum(int[] arr, int k) {
        int n = arr.length;
        int winSum = 0;
        for (int i = 0; i < k && i < n; i++) winSum += arr[i];
        int best = winSum;
        for (int i = k; i < n; i++) {
            winSum += arr[i] - arr[i - k];
            if (winSum > best) best = winSum;
        }
        return best;
    }
}
