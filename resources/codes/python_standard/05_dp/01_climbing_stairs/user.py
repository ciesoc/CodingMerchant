def climb_stairs(n):
    dp = [1] * (n + 1)
    for i in range(2, n + 1):
        a, b = dp[i - 1], dp[i - 2]
        dp[i] = a + b
    return dp[n]
