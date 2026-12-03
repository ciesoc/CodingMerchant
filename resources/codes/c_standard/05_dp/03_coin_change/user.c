int coinChange(const int coins[], int k, int amount) {
    const int INF = 99;
    int dp[64];
    dp[0] = 0;
    for (int a = 1; a <= amount; ++a) {
        dp[a] = INF;
        for (int i = 0; i < k; ++i) {
            if (coins[i] <= a && dp[a - coins[i]] + 1 < dp[a]) {
                dp[a] = dp[a - coins[i]] + 1;
            }
        }
    }
    return dp[amount] >= INF ? -1 : dp[amount];
}
