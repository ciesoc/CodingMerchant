#include <vector>
#include "cm_tracer.h"

int main() {
    std::vector<int> raw = cm::read_input({1, 2, 5});
    std::vector<int> coins = {1, 2, 5};
    if (raw.size() >= 2 && raw.size() <= 5) {
        bool ok = true;
        for (int c : raw) if (c <= 0 || c > 20) ok = false;
        if (ok) coins = raw;
    }
    int amount = 11;
    const int INF = 99;
    std::vector<int> dp(amount + 1, INF);
    dp[0] = 0;
    std::vector<int> sorted = {0};
    CM_INIT(dp, "Coin Change DP (amount=11, 99=INF)");
    for (int a = 1; a <= amount; ++a) {
        for (int c : coins) {
            if (c <= a && dp[a - c] != INF) {
                CM_COMPARE(dp, a - c, a, sorted, "Try transition dp[a-c] + 1");
                if (dp[a - c] + 1 < dp[a]) {
                    dp[a] = dp[a - c] + 1;
                    CM_SET(dp, a, sorted, "Update dp[a]");
                }
            }
        }
        if (dp[a] < INF) sorted.push_back(a);
    }
    CM_DONE(dp, sorted, "Coin Change DP complete");
    return 0;
}
