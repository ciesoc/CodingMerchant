import cm_tracer as cm

arr = cm.read_input([7, 1, 5, 3, 6, 4, 9, 2])
n = len(arr)
min_p = arr[0] if n > 0 else 0
min_idx = max_profit = buy_idx = sell_idx = 0
cm.CM_INIT(arr, "Best Time to Buy & Sell Stock")
for i in range(1, n):
    profit = arr[i] - min_p
    cm.CM_COMPARE(arr, min_idx, i, [], f"Day {i} price={arr[i]}, profit={profit}", {"min_price": min_p, "profit": profit})
    if arr[i] < min_p:
        min_p = arr[i]; min_idx = i
        cm.CM_MARK(arr, i, i, [], f"New min price {min_p} at day {i}")
    elif profit > max_profit:
        max_profit = profit; buy_idx = min_idx; sell_idx = i
        cm.CM_SORTED(arr, [buy_idx, sell_idx], f"New max profit={max_profit} (buy {buy_idx} -> sell {sell_idx})")
cm.CM_DONE(arr, [buy_idx, sell_idx] if max_profit > 0 else [], f"Max profit = {max_profit}", {"max_profit": max_profit})
