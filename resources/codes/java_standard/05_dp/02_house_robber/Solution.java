public class Solution {
    public static int rob(int[] nums) {
        if (nums.length == 1) return nums[0];
        int[] dp = nums.clone();
        dp[1] = Math.max(nums[0], nums[1]);
        for (int i = 2; i < nums.length; i++) {
            int take = dp[i - 2] + nums[i], skip = dp[i - 1];
            dp[i] = Math.max(take, skip);
        }
        return dp[nums.length - 1];
    }
}
