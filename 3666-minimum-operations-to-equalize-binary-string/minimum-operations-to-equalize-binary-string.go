// Package minimumoperationstoequalizebinarystring is LeetCode problem 3666, Minimum Operations to Equalize Binary String.
//
// Return the minimum number of operations flipping exactly k bits to make a binary string all '1's, or -1.
//
// https://leetcode.com/problems/minimum-operations-to-equalize-binary-string/
//
// You are given a binary string s, and an integer k.
//
// In one operation, you must choose exactly k different indices and flip each '0' to '1' and each '1' to '0'.
//
// Return the minimum number of operations required to make all characters in the string equal to '1'. If it is not possible, return -1.
//
// Constraints:
//
// - 1 <= s.length <= 10^5
// - s[i] is either '0' or '1'.
// - 1 <= k <= s.length
package minimumoperationstoequalizebinarystring

import (
	"strings"
)

const zeros, steps = 0, 1

// State is the zeros left and the steps taken to leave them.
type State [2]int

func minOperations(s string, k int) int {
	// Approach: Use BFS over the number of zeros left, stepping by twos through the reachable counts, with a shortcut when half the zeros can flip.
	n := len(s)

	// Count the number of zeros in the string
	zeroCount := strings.Count(s, "0")

	// If zeroCount is divisible by k, we can do it in zeroCount/k steps
	if zeroCount%k == 0 {
		return zeroCount / k
	}

	// We use BFS where each state is the number of zeros left in the string.
	// Each operation: pick exactly k indices to flip (0->1 or 1->0).
	// For each state, we try all possible numbers of zeros to flip to ones (flipToOne).
	visited := make([]bool, n+1) // visited[i] = true if we've seen i zeros before
	queue := []State{{zeros: zeroCount, steps: 0}}
	visited[zeroCount] = true

	for len(queue) > 0 {
		curr := queue[0]
		queue = queue[1:]

		// For the current number of zeros, try all possible ways to flip k indices:
		// flipToOne: number of zeros to flip to ones (0 <= flipToOne <= min(k, curr.zeros))
		// The rest (k - flipToOne) flips must be ones to zeros, so:
		//   k - flipToOne <= number of ones = n - curr.zeros
		//   flipToOne >= k + curr.zeros - n
		// So flipToOne in [max(0, k+curr.zeros-n), min(k, curr.zeros)]
		minFlipToOne, maxFlipToOne := max(k+curr[zeros]-n, 0), min(k, curr[zeros])

		// Special case: If the current number of zeros is even, and it's possible to flip exactly half of them in one operation,
		// then in two operations we can turn all zeros to ones:
		//   - First operation: flip half of the zeros to ones, and the rest of the flips on ones (which become zeros)
		//   - Second operation: flip the remaining zeros (now half the original zeros) to ones, and again flip enough ones to zeros to reach k flips
		// This shortcut applies only if flipToOne = curr[zeros]/2 is within the valid range [minFlipToOne, maxFlipToOne].
		if curr[zeros]%2 == 0 {
			flipToOne := curr[zeros] / 2
			if minFlipToOne <= flipToOne && flipToOne <= maxFlipToOne {
				return curr[steps] + 2
			}
		}

		// After flipping:
		//   - flipToOne zeros become ones
		//   - (k - flipToOne) ones become zeros
		// So, new zero count:
		nextZero := curr[zeros] + k - 2*maxFlipToOne

		// Try all possible flipToOne values in the valid range.
		for range maxFlipToOne - minFlipToOne + 1 {
			if !visited[nextZero] {
				visited[nextZero] = true
				queue = append(queue, State{zeros: nextZero, steps: curr[steps] + 1})
			}

			nextZero += 2
		}
	}

	// If we exhaust all possibilities and can't reach all ones, return -1.
	return -1
}
