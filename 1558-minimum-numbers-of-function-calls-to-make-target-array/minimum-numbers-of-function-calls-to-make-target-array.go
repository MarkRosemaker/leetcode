// Package minimumnumbersoffunctioncallstomaketargetarray is LeetCode problem 1558, Minimum Numbers of Function Calls to Make Target Array.
//
// Return the minimum number of increments and doublings to turn an array of zeros into nums.
//
// https://leetcode.com/problems/minimum-numbers-of-function-calls-to-make-target-array/
//
// You are given an integer array nums. You have an integer array arr of the same length with all values set to 0 initially. You also have the following modify function:
//
// sample_2_1887.png
//
// You want to use the modify function to convert arr to nums using the minimum number of calls.
//
// Return the minimum number of function calls to make nums from arr.
//
// The test cases are generated so that the answer fits in a 32-bit signed integer.
//
// Constraints:
//
// - 1 <= nums.length <= 10^5
// - 0 <= nums[i] <= 10^9
package minimumnumbersoffunctioncallstomaketargetarray

import "math/bits"

func minOperations(nums []int) int {
	// Approach: Count set bits across all numbers as increments and add the largest bit length minus one as shared doublings.
	numOpsIncrement, numOpsDoubling := 0, 0
	for _, num := range nums {
		if num == 0 {
			continue // no operations needed
		}

		numOpsIncrement += bits.OnesCount(uint(num))
		if shift := bits.Len(uint(num)) - 1; shift > numOpsDoubling {
			numOpsDoubling = shift
		}
	}

	return numOpsIncrement + numOpsDoubling
}

func minOperations2(nums []int) int {
	numOpsIncrement, numOpsDoubling := 0, 0
	for _, num := range nums {
		if num == 0 {
			continue // no operations needed
		}

		doublings := 0
		for num > 1 {
			// Make the number even
			if num%2 == 1 {
				num--
				numOpsIncrement++
			}

			num /= 2
			doublings++
		}

		// Initial increment from 0 to 1
		numOpsIncrement++

		if numOpsDoubling < doublings {
			numOpsDoubling = doublings
		}
	}

	return numOpsIncrement + numOpsDoubling
}
