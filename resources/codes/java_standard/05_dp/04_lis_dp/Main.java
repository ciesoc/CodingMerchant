import java.util.*;

public class Main {
    public static void main(String[] args) {
        int[] nums = CMTracer.readInput(new int[]{10, 9, 2, 5, 3, 7, 101, 18});
        int n = nums.length;
        int[] dp = new int[n];
        Arrays.fill(dp, 1);
        CMTracer.CM_INIT(dp, "LIS DP initialized");
        for (int i = 1; i < n; i++) {
            for (int j = 0; j < i; j++) {
                CMTracer.CM_COMPARE(dp, j, i, null, "nums[" + j + "]=" + nums[j] + " vs nums[" + i + "]=" + nums[i]);
                if (nums[j] < nums[i] && dp[j] + 1 > dp[i]) {
                    dp[i] = dp[j] + 1;
                    CMTracer.CM_SET(dp, i, null, "dp[" + i + "] = " + dp[i]);
                }
            }
        }
        List<Integer> all = new ArrayList<>();
        for (int i = 0; i < n; i++) all.add(i);
        CMTracer.CM_DONE(dp, all, "LIS DP complete");
    }
}
