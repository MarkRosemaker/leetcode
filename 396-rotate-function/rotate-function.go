// Package rotatefunction is LeetCode problem 396, Rotate Function.
//
// Return the maximum value of the rotation function F over all rotations of an array.
//
// https://leetcode.com/problems/rotate-function/
//
// You are given an integer array nums of length n.
//
// Assume arr_k to be an array obtained by rotating nums by k positions clock-wise. We define the rotation function F on nums as follow:
//
// - F(k) = 0 * arr_k[0] + 1 * arr_k[1] + ... + (n - 1) * arr_k[n - 1].
//
// Return the maximum value of F(0), F(1), ..., F(n-1).
//
// The test cases are generated so that the answer fits in a 32-bit integer.
//
// Constraints:
//
// - n == nums.length
// - 1 <= n <= 10^5
// - -100 <= nums[i] <= 100
package rotatefunction

func maxRotateFunction(nums []int) int {
	// Approach: Compute F(0) and the total sum, then derive each next rotation as the previous value plus the sum minus n times the wrapped element.
	sum := 0
	fk := 0
	for i, num := range nums {
		sum += num

		// e.g. for [4, 3, 2, 6]:
		// F(0) = (0 * 4) + (1 * 3) + (2 * 2) + (3 * 6)
		fk += i * num
	}

	res := fk
	for i, n := 1, len(nums); i < n; i++ {
		// e.g. for [4, 3, 2, 6]:
		// F(1) = (0 * 6) + (1 * 4) + (2 * 3) + (3 * 2) = sum - (n * 6) + F(0)
		if fk += sum - n*nums[(n-i)%n]; fk > res {
			res = fk
		}
	}

	return res
}
