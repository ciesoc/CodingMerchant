import java.util.*;

public class Main {
    public static void main(String[] args) {
        int[] raw = CMTracer.readInput(new int[]{1, 2, 5});
        int[] coins = new int[]{1, 2, 5};
        if (raw.length >= 2 && raw.length <= 5) {
            boolean ok = true;
            for (int c : raw) if (c <= 0 || c > 20) ok = false;
            if (ok) coins = raw;
        }
        int amount = 11, INF = 99;
        int[] dp = new int[amount + 1];
        for (int i = 1; i <= amount; i++) dp[i] = INF;
        List<Integer> sorted = new ArrayList<>(Collections.singletonList(0));
        CMTracer.CM_INIT(dp, "Coin Change DP (amount=11)");
        for (int a = 1; a <= amount; a++) {
            for (int c : coins) {
                if (c <= a && dp[a - c] != INF) {
                    CMTracer.CM_COMPARE(dp, a - c, a, sorted, "Try coin " + c);
                    if (dp[a - c] + 1 < dp[a]) {
                        dp[a] = dp[a - c] + 1;
                        CMTracer.CM_SET(dp, a, sorted, "dp[" + a + "] = " + dp[a]);
                    }
                }
            }
            if (dp[a] < INF) sorted.add(a);
        }
        CMTracer.CM_DONE(dp, sorted, "Min coins = " + dp[amount]);
    }
}
