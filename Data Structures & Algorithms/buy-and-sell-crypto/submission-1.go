func maxProfit(prices []int) int {
	max_profit := 0
	min_so_far := prices[0]

	for i := 0; i < len(prices); i++ {
		sell_price := prices[i]
		buy_price := min_so_far
		profit := sell_price - buy_price
		max_profit = max(profit, max_profit)
		min_so_far = min(min_so_far, prices[i])
	}
	return max_profit
}
