// Package sumofevennumbersafterqueries is LeetCode problem 985, Sum of Even Numbers After Queries.
//
// Return the sum of the even values of an array after each query adds a value to one element.
//
// https://leetcode.com/problems/sum-of-even-numbers-after-queries/
//
// You are given an integer array nums and an array queries where queries[i] = [val_i, index_i].
//
// For each query i, first, apply nums[index_i] = nums[index_i] + val_i, then print the sum of the even values of nums.
//
// Return an integer array answer where answer[i] is the answer to the i^th query.
//
// Constraints:
//
// - 1 <= nums.length <= 10^4
// - -10^4 <= nums[i] <= 10^4
// - 1 <= queries.length <= 10^4
// - -10^4 <= val_i <= 10^4
// - 0 <= index_i < nums.length
package sumofevennumbersafterqueries

const (
	value = 0
	index = 1
)

func sumEvenAfterQueries(nums []int, queries [][]int) []int {
	// Approach: Keep a running sum of even values, removing the old value and adding the new one when they are even on each query.
	answer := make([]int, len(queries))

	sum := 0
	for _, num := range nums {
		if num%2 == 0 {
			sum += num
		}
	}

	for i, query := range queries {
		// exclude the previous value
		if nums[query[index]]%2 == 0 {
			sum -= nums[query[index]]
		}

		nums[query[index]] += query[value]

		// include the new value
		if nums[query[index]]%2 == 0 {
			sum += nums[query[index]]
		}

		answer[i] = sum
	}

	return answer
}

func sumEvenAfterQueries2(nums []int, queries [][]int) []int {
	answer := make([]int, len(queries))

	sum := 0
	for _, num := range nums {
		if num%2 == 0 {
			sum += num
		}
	}

	for i, query := range queries {
		prev := nums[query[index]]
		nums[query[index]] += query[value]

		if prev%2 == 0 {
			if query[value]%2 == 0 {
				sum += query[value] // both even
			} else {
				sum -= prev // val makes it uneven
			}
		} else if query[value]%2 != 0 {
			sum += nums[query[index]] // both uneven, are now even
		} // else: previous and current is uneven

		answer[i] = sum
	}

	return answer
}
