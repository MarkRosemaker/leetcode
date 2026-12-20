// Package countdigitappearances is LeetCode problem 3895, Count Digit Appearances.
//
// Return the number of times a digit appears in the elements of an array.
//
// https://leetcode.com/problems/count-digit-appearances/
//
// You are given an integer array nums and an integer digit.
//
// Return the total number of times digit appears in the decimal representation of all elements in nums.
//
// Constraints:
//
// - 1 <= nums.length <= 1000
// - 1 <= nums[i] <= 10^6
// - 0 <= digit <= 9
package countdigitappearances

func countDigitOccurrences(nums []int, digit int) int {
	// Approach: Walk each number's digits by repeated division by ten, counting those equal to the target digit.
	count := 0

	for _, num := range nums {
		for num > 0 {
			rightDigit := num % 10
			if rightDigit == digit {
				count++
			}

			num /= 10
		}
	}

	return count
}
