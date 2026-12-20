// Package dominoandtrominotiling is LeetCode problem 790, Domino and Tromino Tiling.
//
// Return the number of ways to tile a 2 x n board with dominoes and trominoes, modulo 10^9 + 7.
//
// https://leetcode.com/problems/domino-and-tromino-tiling/
//
// You have two types of tiles: a 2 x 1 domino shape and a tromino shape. You may rotate these shapes.
//
// lc-domino.jpg
//
// Given an integer n, return the number of ways to tile an 2 x n board. Since the answer may be very large, return it modulo 10^9 + 7.
//
// In a tiling, every square must be covered by a tile. Two tilings are different if and only if there are two 4-directionally adjacent cells on the board such that exactly one of the tilings has both squares occupied by a tile.
//
// Constraints:
//
// - 1 <= n <= 1000
package dominoandtrominotiling

const divisor = 1e9 + 7

var cache = []int{1, 1, 2}

func numTilings(n int) int {
	// Approach: Recurse with a memo across calls on the recurrence f(n) = 2f(n-1) + f(n-3).
	if n < len(cache) {
		return cache[n]
	}

	res := (2*numTilings(n-1) + numTilings(n-3)) % divisor
	cache = append(cache, res)

	return res
}

// Solution 2: O(1) space, O(n) complexity.
func numTilings2(n int) int {
	if n == 1 {
		return 1
	}

	// Use (prev,cur,next) to track dp[i-3], dp[i-2], dp[i-1].
	prev, cur, next := 1, 1, 2
	for range n - 2 {
		prev, cur, next = cur, next, (2*next+prev)%divisor
	}

	return next
}

const matrixDim = 3

var transitionMatrix = [][matrixDim]int{{2, 0, 1}, {1, 0, 0}, {0, 1, 0}}

// Solution 3: O(1) space, O(1) complexity
// Using a formula.
func numTilings3(n int) int {
	// Handle base cases directly
	switch n {
	case 1:
		return 1 // Only one way: vertical domino
	case 2:
		return 2 // Two ways: two vertical dominoes or two horizontal dominoes
	}

	// For n >= 3, use matrix exponentiation: t^(n-2)
	powerMatrix := matrixPower(transitionMatrix, n-2)
	// Compute f(n) = (t^(n-2)[0][0] * f(2) + t^(n-2)[0][1] * f(1) + t^(n-2)[0][2] * f(0))
	// Here, f(2) = 2, f(1) = 1, and f(0) = 1 (implicitly), adjusted in the formula
	return (powerMatrix[0][0]*2 + powerMatrix[0][1] + powerMatrix[0][2]) % divisor
}

// matrixPower computes base^exp using exponentiation by squaring for O(log n) efficiency.
func matrixPower(base [][matrixDim]int, exp int) [][matrixDim]int {
	// Initialize result as the 3x3 identity matrix
	result := [][matrixDim]int{
		{1, 0, 0},
		{0, 1, 0},
		{0, 0, 1},
	}
	for exp > 0 {
		// If exponent is odd, multiply result by base
		if exp%2 == 1 {
			result = matrixMultiply(result, base)
		}

		// Square the base
		base = matrixMultiply(base, base)

		// Halve the exponent
		exp /= 2
	}

	return result
}

// matrixMultiply multiplies two 3x3 matrices, applying modulo divisor to each element.
func matrixMultiply(a, b [][matrixDim]int) [][matrixDim]int {
	product := make([][matrixDim]int, matrixDim)
	for i := range matrixDim {
		for j := range matrixDim {
			sum := 0
			for k := range matrixDim {
				sum = (sum + a[i][k]*b[k][j]) % divisor
			}

			product[i][j] = sum
		}
	}

	return product
}
