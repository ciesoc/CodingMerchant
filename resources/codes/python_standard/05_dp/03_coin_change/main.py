import cm_tracer as cm

raw = cm.read_input([1, 2, 5])
coins = raw if (2 <= len(raw) <= 5 and all(0 < c <= 20 for c in raw)) else [1, 2, 5]
amount, INF = 11, 99
dp = [0] + [INF] * amount
sorted_idx = [0]
cm.CM_INIT(dp, f"Coin Change DP (amount={amount}, 99=INF)", {"coins": coins})
for a in range(1, amount + 1):
    for c in coins:
        if c <= a and dp[a - c] != INF:
            cm.CM_COMPARE(dp, a - c, a, sorted_idx, f"Try coin {c}: dp[{a-c}]+1={dp[a-c]+1}")
            if dp[a - c] + 1 < dp[a]:
                dp[a] = dp[a - c] + 1
                cm.CM_SET(dp, a, sorted_idx, f"dp[{a}] = {dp[a]}")
    if dp[a] < INF:
        sorted_idx.append(a)
cm.CM_DONE(dp, sorted_idx, f"Min coins for {amount} = {dp[amount]}")
