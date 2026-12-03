public class Solution {
    public static int climbStairs(int n) {
        int[] dp = new int[n + 1];
        dp[0] = 1; dp[1] = 1;
        for (int i = 2; i <= n; i++) {
            int a = dp[i - 1], b = dp[i - 2];
            dp[i] = a + b;
        }
        return dp[n];
    }
}
