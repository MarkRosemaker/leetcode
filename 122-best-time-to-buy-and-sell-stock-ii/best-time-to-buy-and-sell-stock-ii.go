// Package besttimetobuyandsellstockii is LeetCode problem 122, Best Time to Buy and Sell Stock II.
//
// Return the maximum profit from buying and selling a stock any number of times, holding at most one share.
//
// https://leetcode.com/problems/best-time-to-buy-and-sell-stock-ii/
//
// You are given an integer array prices where prices[i] is the price of a given stock on the i^th day.
//
// On each day, you may decide to buy and/or sell the stock. You can only hold at most one share of the stock at any time. However, you can sell and buy the stock multiple times on the same day, ensuring you never hold more than one share of the stock.
//
// Find and return the maximum profit you can achieve.
//
// Constraints:
//
// - 1 <= prices.length <= 3 * 10^4
// - 0 <= prices[i] <= 10^4
package besttimetobuyandsellstockii

func maxProfit(prices []int) int {
	// Approach: Sum every positive difference between consecutive days' prices.
	res := 0

	// just sum up all positive differences from one day to the next
	for i, price := range prices[1:] {
		if profit := price - prices[i]; profit > 0 {
			res += profit
		}
	}

	return res
}
