// Package maximumprofitofoperatingacentennialwheel is LeetCode problem 1599, Maximum Profit of Operating a Centennial Wheel.
//
// Return the number of rotations of a Ferris wheel that maximizes its profit, or -1.
//
// https://leetcode.com/problems/maximum-profit-of-operating-a-centennial-wheel/
//
// You are the operator of a Centennial Wheel that has four gondolas, and each gondola has room for up to four people. You have the ability to rotate the gondolas counterclockwise, which costs you runningCost dollars.
//
// You are given an array customers of length n where customers[i] is the number of new customers arriving just before the i^th rotation (0-indexed). This means you must rotate the wheel i times before the customers[i] customers arrive. You cannot make customers wait if there is room in the gondola. Each customer pays boardingCost dollars when they board on the gondola closest to the ground and will exit once that gondola reaches the ground again.
//
// You can stop the wheel at any time, including before serving all customers. If you decide to stop serving customers, all subsequent rotations are free in order to get all the customers down safely. Note that if there are currently more than four customers waiting at the wheel, only four will board the gondola, and the rest will wait for the next rotation.
//
// Return the minimum number of rotations you need to perform to maximize your profit. If there is no scenario where the profit is positive, return -1.
//
// Constraints:
//
// - n == customers.length
// - 1 <= n <= 10^5
// - 0 <= customers[i] <= 50
// - 1 <= boardingCost, runningCost <= 100
package maximumprofitofoperatingacentennialwheel

const customersPerGondola = 4

func minOperationsMaxProfit(customers []int, boardingCost, runningCost int) int {
	// Approach: Simulate each rotation, boarding up to four waiting customers, and record the earliest rotation with the highest profit.
	// Keep track of the maximum profit and the minimum number of rotations needed to achieve that profit.
	// If the profit is never positive, return -1.
	maxProfit, minRotations := 0, -1

	// Keep track of the number of customers waiting, the profit, and the number of rotations.
	var waiting, profit, rotations int

	// Helper function to board customers and calculate profit.
	boardPeople := func() {
		// Customers board the gondola
		numBoarding := min(waiting, customersPerGondola)
		waiting -= numBoarding

		// Calculate the profit
		profit += numBoarding * boardingCost

		// The wheel rotates
		profit -= runningCost
		rotations++

		// If the profit exceeds the maximum profit,
		// update the maximum profit and the minimum rotations.
		if profit > maxProfit {
			maxProfit = profit
			minRotations = rotations
		}
	}

	for _, arriving := range customers {
		// Customers arrive and are waiting
		waiting += arriving

		boardPeople()
	}

	// After all customers have arrived, continue boarding until there are no more waiting customers.
	for waiting > 0 {
		boardPeople()
	}

	return minRotations
}
