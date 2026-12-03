#include "cm_tracer.h"

int main(void) {
    int fb[] = {1, 2, 5};
    int coins[64];
    int k = cm_read_input(coins, 64, fb, 3);
    if (k < 2 || k > 5) { coins[0] = 1; coins[1] = 2; coins[2] = 5; k = 3; }
    else {
        for (int i = 0; i < k; ++i) if (coins[i] <= 0 || coins[i] > 20) { coins[0] = 1; coins[1] = 2; coins[2] = 5; k = 3; break; }
    }
    int amount = 11, INF = 99, dp[12], sorted[12], ns = 0;
    dp[0] = 0;
    for (int i = 1; i <= amount; ++i) dp[i] = INF;
    sorted[ns++] = 0;
    CM_INIT(dp, amount + 1, "Coin Change DP (amount=11)");
    for (int a = 1; a <= amount; ++a) {
        for (int i = 0; i < k; ++i) {
            int c = coins[i];
            if (c <= a && dp[a - c] != INF) {
                CM_COMPARE(dp, amount + 1, a - c, a, sorted, ns, "Try coin c");
                if (dp[a - c] + 1 < dp[a]) {
                    dp[a] = dp[a - c] + 1;
                    CM_SET(dp, amount + 1, a, sorted, ns, "Update dp[a]");
                }
            }
        }
        if (dp[a] < INF) sorted[ns++] = a;
    }
    CM_DONE(dp, amount + 1, sorted, ns, "Coin Change DP complete");
    return 0;
}
