import java.util.*;

public class Main {
    public static void main(String[] args) {
        int[] inp = CMTracer.readInput(new int[]{1, 1, 0, 0, 0, 0, 0, 0});
        int n = Math.max(5, Math.min(12, inp.length));
        int[] arr = new int[n];
        arr[0] = 1; arr[1] = 1;
        List<Integer> sorted = new ArrayList<>(Arrays.asList(0, 1));
        CMTracer.CM_INIT(arr, "Climbing Stairs DP");
        for (int i = 2; i < n; i++) {
            CMTracer.CM_COMPARE(arr, i - 1, i - 2, sorted, "dp[" + i + "] = dp[" + (i - 1) + "] + dp[" + (i - 2) + "]");
            arr[i] = arr[i - 1] + arr[i - 2];
            sorted.add(i);
            CMTracer.CM_SET(arr, i, sorted, "dp[" + i + "] = " + arr[i]);
        }
        CMTracer.CM_DONE(arr, sorted, "Climbing Stairs DP complete");
    }
}
