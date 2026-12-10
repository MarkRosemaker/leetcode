// Package longestconsecutivesequence is LeetCode problem 128, Longest Consecutive Sequence.
//
// Return the length of the longest consecutive elements sequence in an unsorted array.
//
// https://leetcode.com/problems/longest-consecutive-sequence/
//
// Given an unsorted array of integers nums, return the length of the longest consecutive elements sequence.
//
// You must write an algorithm that runs in O(n) time.
//
// Constraints:
//
// - 0 <= nums.length <= 10^5
// - -10^9 <= nums[i] <= 10^9
package longestconsecutivesequence

func longestConsecutive(nums []int) int {
	// Approach: Use a hash map to track streak counts and iterate to find the longest sequence.
	// O(n) - check which numbers exist and their initial streak count
	streaks := map[int]int{}
	for _, n := range nums {
		streaks[n] = 1
	}

	res := 0
	// O(n) - analyze the streak count
	// Though we have another loop inside this one, the complexity is still O(n)
	// because the inner loop deletes map values, thus saving us iterations for the outer loop
	for n, streak := range streaks {
		// go back as far as possible and count the streaks
		for i := n - 1; ; i-- {
			// the previous streak count
			prev := streaks[i]

			// delete the streak count because we will now analyze it
			delete(streaks, i)

			switch prev {
			case 1:
				// previous number may or may not have numbers before it
				// just increment the streak and continue
				streak++
				continue
			case 0: // previous number is not part of the input
			default:
				// previous number was analyzed and has a streak count of over 1
				// add the previous streak count to this streak count
				// and end loop (because we already analyzed the lower numbers)
				streak += prev
			}

			// save what we have learned and end the loop
			streaks[n] = streak
			if streak > res {
				res = streak
			}

			break
		}
	}

	return res
}
