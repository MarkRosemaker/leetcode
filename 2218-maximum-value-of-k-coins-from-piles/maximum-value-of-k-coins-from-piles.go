// Package maximumvalueofkcoinsfrompiles is LeetCode problem 2218, Maximum Value of K Coins From Piles.
//
// Return the maximum total value of k coins taken from the tops of piles.
//
// https://leetcode.com/problems/maximum-value-of-k-coins-from-piles/
//
// There are n piles of coins on a table. Each pile consists of a positive number of coins of assorted denominations.
//
// In one move, you can choose any coin on top of any pile, remove it, and add it to your wallet.
//
// Given a list piles, where piles[i] is a list of integers denoting the composition of the i^th pile from top to bottom, and a positive integer k, return the maximum total value of coins you can have in your wallet if you choose exactly k coins optimally.
//
// Constraints:
//
// - n == piles.length
// - 1 <= n <= 1000
// - 1 <= piles[i][j] <= 10^5
// - 1 <= k <= sum(piles[i].length) <= 2000
package maximumvalueofkcoinsfrompiles

func maxValueOfCoins(piles [][]int, k int) int {
	// Approach: Recurse over the piles with memoization, trying every number of coins taken from the top of the current pile.
	// record the sums of taking a certain number of coins from each pile
	allSums := make([][]int, len(piles))
	for i := range allSums {
		// make a slice to store the sums of taking j coins from the pile
		// and the best result for the next piles
		allSums[i] = make([]int, k+1)
	}

	return dp(piles, allSums, 0, k)
}

func dp(piles, allSums [][]int, i, k int) int {
	if k == 0 || i == len(allSums) {
		return 0 // no more coins to take
	}

	sums := allSums[i]

	// check if we have already calculated the result for the current pile
	if sums[k] != 0 {
		return sums[k]
	}

	// calculate the result for the next piles
	res := 0
	cur := 0

	// loop through the sums of current pile and the next piles
	pile := piles[i]
	for j := range min(len(pile), k) + 1 {
		if j > 0 {
			cur += pile[j-1]
		}

		res = max(res, cur+dp(piles, allSums, i+1, k-j))
	}

	// save the result for the current pile
	sums[k] = res

	return res
}
