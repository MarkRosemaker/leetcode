// Package besttimetobuyandsellstock is LeetCode problem 121, Best Time to Buy and Sell Stock.
//
// Return the maximum profit by choosing a single day to buy and a different day to sell stock.
//
// https://leetcode.com/problems/best-time-to-buy-and-sell-stock/
//
// You are given an array prices where prices[i] is the price of a given stock on the i^th day.
//
// You want to maximize your profit by choosing a single day to buy one stock and choosing a different day in the future to sell that stock.
//
// Return the maximum profit you can achieve from this transaction. If you cannot achieve any profit, return 0.
//
// Constraints:
//
// - 1 <= prices.length <= 10^5
// - 0 <= prices[i] <= 10^4
package besttimetobuyandsellstock

func maxProfit(prices []int) int {
	// Approach: Track the minimum price to buy and calculate the profit for each day, update max profit.
	res := 0
	cost := prices[0]
	for _, price := range prices[1:] {
		// check how much profit we would make on that day
		if profit := price - cost; profit > res {
			res = profit // sell on this day
		} else if profit < 0 { // check if we should buy on that day
			cost = price
		}
	}

	return res
}
