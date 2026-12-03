def max_profit(prices):
    min_price, best = prices[0], 0
    for p in prices[1:]:
        profit = p - min_price
        if p < min_price:
            min_price = p
        elif profit > best:
            best = profit
    return best
