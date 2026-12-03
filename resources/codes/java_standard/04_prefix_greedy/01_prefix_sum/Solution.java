public class Solution {
    public static void buildPrefixSum(int[] arr) {
        for (int i = 1; i < arr.length; i++) {
            int prev = arr[i - 1], cur = arr[i];
            arr[i] = prev + cur;
        }
    }
}
