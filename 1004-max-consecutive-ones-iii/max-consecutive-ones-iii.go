// Package maxconsecutiveonesiii is LeetCode problem 1004, Max Consecutive Ones III.
//
// Return the maximum number of consecutive 1's in a binary array after flipping at most k 0's.
//
// https://leetcode.com/problems/max-consecutive-ones-iii/
//
// Given a binary array nums and an integer k, return the maximum number of consecutive 1's in the array if you can flip at most k 0's.
//
// Constraints:
//
// - 1 <= nums.length <= 10^5
// - nums[i] is either 0 or 1.
// - 0 <= k <= nums.length
package maxconsecutiveonesiii

func longestOnes(nums []int, k int) int {
	// Approach: Use a sliding window that counts zeros and shrinks from the left while it holds more than k of them.
	var (
		l     int // sliding window from l to r
		zeros int // count of zeros in the window
		res   int // the ultimate result
	)

	for r, num := range nums {
		// if we have more zeros than k in the window, move left pointer forward
		// because we can't flip them all anyway
		for k < zeros {
			if nums[l] == 0 {
				zeros-- // this zero is no longer in the window
			}

			l++
		}

		if num == 0 {
			zeros++ // count the zero
		}

		if zeros <= k { // can flip all zeros, we found a possible solution
			res = max(res, r-l+1)
		}
	}

	return res
}
