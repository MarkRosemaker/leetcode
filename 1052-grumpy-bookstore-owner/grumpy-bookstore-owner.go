// Package grumpybookstoreowner is LeetCode problem 1052, Grumpy Bookstore Owner.
//
// Return the maximum number of satisfied customers when the grumpy owner can stay calm for some consecutive minutes.
//
// https://leetcode.com/problems/grumpy-bookstore-owner/
//
// There is a bookstore owner that has a store open for n minutes. You are given an integer array customers of length n where customers[i] is the number of the customers that enter the store at the start of the i^th minute and all those customers leave after the end of that minute.
//
// During certain minutes, the bookstore owner is grumpy. You are given a binary array grumpy where grumpy[i] is 1 if the bookstore owner is grumpy during the i^th minute, and is 0 otherwise.
//
// When the bookstore owner is grumpy, the customers entering during that minute are not satisfied. Otherwise, they are satisfied.
//
// The bookstore owner knows a secret technique to remain not grumpy for minutes consecutive minutes, but this technique can only be used once.
//
// Return the maximum number of customers that can be satisfied throughout the day.
//
// Constraints:
//
// - n == customers.length == grumpy.length
// - 1 <= minutes <= n <= 2 * 10^4
// - 0 <= customers[i] <= 1000
// - grumpy[i] is either 0 or 1.
package grumpybookstoreowner

const isGrumpy, isNotGrumpy = 1, 0

func maxSatisfied(customers, grumpy []int, minutes int) int {
	// Approach: Sum the customers already satisfied, then slide a window of the given length to find the most grumpy-minute customers recovered.
	n := len(customers)

	// Sum up the number of satisfied customers when the bookstore owner is not grumpy.
	numSatisfied := 0
	for i := range n {
		if grumpy[i] == isNotGrumpy {
			numSatisfied += customers[i]
		}
	}

	// A rolling sum of satisfied customers due to the secret technique.
	numRecovered := 0
	for i := range minutes {
		if grumpy[i] == isGrumpy {
			numRecovered += customers[i]
		}
	}

	// The maximum number of customers that can be satisfied using the secret technique.
	maxRecovered := numRecovered

	right := minutes
	for left := range n - minutes {
		// Move the window of secret technique to the right by one minute.
		numRecovered += customers[right]*grumpy[right] - customers[left]*grumpy[left]
		right++

		// Update the maximum number of customers that can be satisfied using the secret technique.
		if numRecovered > maxRecovered {
			maxRecovered = numRecovered
		}
	}

	return numSatisfied + maxRecovered
}
