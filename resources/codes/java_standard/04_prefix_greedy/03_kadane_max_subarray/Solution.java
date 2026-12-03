public class Solution {
    public static int maxSubArray(int[] arr) {
        int cur = arr[0], best = arr[0];
        for (int i = 1; i < arr.length; i++) {
            if (cur + arr[i] < arr[i]) {
                cur = arr[i];
            } else {
                cur += arr[i];
            }
            if (cur > best) best = cur;
        }
        return best;
    }
}
