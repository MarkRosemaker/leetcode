// Package heightchecker is LeetCode problem 1051, Height Checker.
//
// Return the number of students who are not standing where they would be if sorted by height.
//
// https://leetcode.com/problems/height-checker/
//
// A school is trying to take an annual photo of all the students. The students are asked to stand in a single file line in non-decreasing order by height. Let this ordering be represented by the integer array expected where expected[i] is the expected height of the i^th student in line.
//
// You are given an integer array heights representing the current order that the students are standing in. Each heights[i] is the height of the i^th student in line (0-indexed).
//
// Return the number of indices where heights[i] != expected[i].
//
// Constraints:
//
// - 1 <= heights.length <= 100
// - 1 <= heights[i] <= 100
package heightchecker

const maxHeight = 100

func heightChecker(heights []int) int {
	// Approach: Use counting sort on the heights and count positions where the sorted order differs from the given one.
	// Count the heights of all the students
	heightCount := [maxHeight + 1]int{}
	for _, height := range heights {
		heightCount[height]++
	}

	// For each height, compare with the current order
	res := 0
	i := 0
	for height, count := range heightCount {
		for count > 0 {
			if height != heights[i] {
				res++
			}

			count--
			i++
		}
	}

	return res
}
