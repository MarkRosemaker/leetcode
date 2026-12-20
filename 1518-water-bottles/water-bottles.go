// Package waterbottles is LeetCode problem 1518, Water Bottles.
//
// Return the maximum number of water bottles you can drink when empty ones can be exchanged for full ones.
//
// https://leetcode.com/problems/water-bottles/
//
// There are numBottles water bottles that are initially full of water. You can exchange numExchange empty water bottles from the market with one full water bottle.
//
// The operation of drinking a full water bottle turns it into an empty bottle.
//
// Given the two integers numBottles and numExchange, return the maximum number of water bottles you can drink.
//
// Constraints:
//
// - 1 <= numBottles <= 100
// - 2 <= numExchange <= 100
package waterbottles

func numWaterBottles(numBottles, numExchange int) int {
	// Approach: Simulate exchanging empty bottles for full ones, drinking them, until too few empties remain.
	// We first drink all water bottles
	res := numBottles

	// NOTE: numBottles now represents empty bottles

	for numBottles >= numExchange {
		// Check how many bottles we will get in the exchange
		newBottles := numBottles / numExchange

		// Exchange empty water bottles and drink them

		// Drink all new bottles
		res += newBottles

		// Combination of giving empty bottles (-newBottles * numExchange),
		// getting filled bottles and drinking them, making them empty (+newBottles)
		numBottles -= newBottles * (numExchange - 1)
	}

	return res
}
