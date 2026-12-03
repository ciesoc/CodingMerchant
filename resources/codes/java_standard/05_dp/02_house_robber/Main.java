import java.util.*;

public class Main {
    public static void main(String[] args) {
        int[] nums = CMTracer.readInput(new int[]{2, 7, 9, 3, 1, 8, 4});
        int n = nums.length;
        int[] arr = nums.clone();
        CMTracer.CM_INIT(arr, "House Robber DP");
        List<Integer> sorted = new ArrayList<>();
        if (n > 0) sorted.add(0);
        if (n > 1) {
            if (nums[1] < nums[0]) {
                arr[1] = nums[0];
                CMTracer.CM_SET(arr, 1, sorted, "dp[1] = " + arr[1]);
            }
            sorted.add(1);
        }
        for (int i = 2; i < n; i++) {
            int take = arr[i - 2] + nums[i], skip = arr[i - 1];
            CMTracer.CM_COMPARE(arr, i - 2, i - 1, sorted, "take=" + take + " vs skip=" + skip);
            arr[i] = Math.max(take, skip);
            sorted.add(i);
            CMTracer.CM_SET(arr, i, sorted, "dp[" + i + "] = " + arr[i]);
        }
        CMTracer.CM_DONE(arr, sorted, "Max loot = " + (n > 0 ? arr[n - 1] : 0));
    }
}
