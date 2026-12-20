// Package checkifnanditsdoubleexist is LeetCode problem 1346, Check If N and Its Double Exist.
//
// Determine if an array holds a number and its double at different indices.
//
// https://leetcode.com/problems/check-if-n-and-its-double-exist/
//
// Given an array arr of integers, check if there exist two indices i and j such that :
//
// - i != j
// - 0 <= i, j < arr.length
// - arr[i] == 2 * arr[j]
//
// Constraints:
//
// - 2 <= arr.length <= 500
// - -10^3 <= arr[i] <= 10^3
package checkifnanditsdoubleexist

type set map[int]struct{}

func (s set) has(num int) bool {
	_, ok := s[num]
	return ok
}

func checkIfExist(arr []int) bool {
	// Approach: Use a hash set of seen numbers and check each number's double and, when even, its half.
	m := make(set, len(arr))
	for _, num := range arr {
		if m.has(num*2) || (num%2 == 0 && m.has(num/2)) {
			return true
		}

		m[num] = struct{}{}
	}

	return false
}
