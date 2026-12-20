// Package loudandrich is LeetCode problem 851, Loud and Rich.
//
// Return, for each person, the quietest person among those with at least as much money.
//
// https://leetcode.com/problems/loud-and-rich/
//
// There is a group of n people labeled from 0 to n - 1 where each person has a different amount of money and a different level of quietness.
//
// You are given an array richer where richer[i] = [a_i, b_i] indicates that a_i has more money than b_i and an integer array quiet where quiet[i] is the quietness of the i^th person. All the given data in richer are logically correct (i.e., the data will not lead you to a situation where x is richer than y and y is richer than x at the same time).
//
// Return an integer array answer where answer[x] = y if y is the least quiet person (that is, the person y with the smallest value of quiet[y]) among all people who definitely have equal to or more money than the person x.
//
// Constraints:
//
// - n == quiet.length
// - 1 <= n <= 500
// - 0 <= quiet[i] < n
// - All the values of quiet are unique.
// - 0 <= richer.length <= n * (n - 1) / 2
// - 0 <= a_i, b_i < n
// - a_i!= b_i
// - All the pairs of richer are unique.
// - The observations in richer are all logically consistent.
package loudandrich

func loudAndRich(richer [][]int, quiet []int) []int {
	// Approach: Sort topologically from richest to poorest with Kahn's algorithm, passing each person's quietest richer-or-equal person down.
	n := len(quiet)

	// Represent each person by a list of people that are poorer than them
	// `richer[i] = [a_i, b_i]` indicates that `a_i` has more money than `b_i`
	poorerThan := make([][]int, n)
	numsRicher := make([]int, n)
	for _, r := range richer {
		poorerThan[r[0]] = append(poorerThan[r[0]], r[1])
		numsRicher[r[1]]++
	}

	// Initialize the answer with the person themself
	answer := make([]int, n)
	for x := range n {
		answer[x] = x
	}

	// Collect people that don't have anyone that is richer than them
	queue := []int{}
	for person, numRicher := range numsRicher {
		if numRicher == 0 {
			queue = append(queue, person)
		}
	}

	for len(queue) > 0 {
		// Pop an element from the queue
		x := queue[0]
		queue = queue[1:]

		for _, p := range poorerThan[x] {
			// Update the answer for this person if necessary
			if prev := answer[x]; quiet[prev] < quiet[answer[p]] {
				answer[p] = prev
			}

			// Add the person to the queue if we processed all richer person than them
			if numsRicher[p]--; numsRicher[p] == 0 {
				queue = append(queue, p)
			}
		}
	}

	return answer
}

func loudAndRich2(richer [][]int, quiet []int) []int {
	n := len(quiet)

	// Represent each person by a list of people that are richer than them
	// `richer[i] = [a_i, b_i]` indicates that `a_i` has more money than `b_i`
	richerThan := make([][]int, n)
	hasPoorer := make([]bool, n)
	for _, r := range richer {
		richerThan[r[1]] = append(richerThan[r[1]], r[0])
		hasPoorer[r[0]] = true
	}

	// Initialize the answer with out of bounds n
	answer := make([]int, n)
	for x := range n {
		answer[x] = n
	}

	var getAnswer func(x int) int

	getAnswer = func(x int) int {
		// Check if we already have an answer
		if answer[x] < n {
			return answer[x]
		}

		// Initialize the result with x
		res := x

		// Loop through all richer people to find the quietest
		for _, p := range richerThan[x] {
			if answer[p] = getAnswer(p); quiet[answer[p]] < quiet[res] {
				res = answer[p]
			}
		}

		return res
	}

	for x, isRich := range hasPoorer {
		if !isRich {
			answer[x] = getAnswer(x)
		}
	}

	return answer
}
