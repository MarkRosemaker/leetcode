// Package addingtwonegabinarynumbers is LeetCode problem 1073, Adding Two Negabinary Numbers.
//
// Add two numbers given as arrays of base -2 digits.
//
// https://leetcode.com/problems/adding-two-negabinary-numbers/
//
// Given two numbers arr1 and arr2 in base -2, return the result of adding them together.
//
// Each number is given in array format: as an array of 0s and 1s, from most significant bit to least significant bit. For example, arr = [1,1,0,1] represents the number (-2)^3 + (-2)^2 + (-2)^0 = -3. A number arr in array, format is also guaranteed to have no leading zeros: either arr == [0] or arr[0] == 1.
//
// Return the result of adding arr1 and arr2 in the same format: as an array of 0s and 1s with no leading zeros.
//
// Constraints:
//
// - 1 <= arr1.length, arr2.length <= 1000
// - arr1[i] and arr2[i] are 0 or 1
// - arr1 and arr2 have no leading zeros
package addingtwonegabinarynumbers

import (
	"slices"
)

func addNegabinary(arr1, arr2 []int) []int {
	// Approach: Add digit-wise, then carry right to left, turning a 2 into -1 on the next digit or +1 on each of the next two.
	if len(arr1) < len(arr2) {
		arr1, arr2 = arr2, arr1
	}

	// prepend zeroes to avoid out of bounds
	res := append([]int{0, 0}, arr1...)

	i := len(res) - len(arr2)
	for _, v := range arr2 {
		res[i] += v
		i++
	}

	for i, v := range slices.Backward(res) {
		if v < 2 {
			continue
		}

		if res[i-1] == 0 {
			// 2*(-2)^n = (-2)^(n+2) +  (-2)^(n+1)
			res[i] -= 2
			res[i-2]++
			res[i-1]++
		} else {
			// 2*(-2)^n = -(-2)^(n+1)
			res[i] -= 2
			res[i-1]--
		}
	}

	// remove zeros
	for len(res) > 1 && res[0] == 0 {
		res = res[1:]
	}

	return res
}
