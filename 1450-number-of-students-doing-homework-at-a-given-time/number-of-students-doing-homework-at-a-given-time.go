// Package numberofstudentsdoinghomeworkatagiventime is LeetCode problem 1450, Number of Students Doing Homework at a Given Time.
//
// Return the number of students doing their homework at a given time.
//
// https://leetcode.com/problems/number-of-students-doing-homework-at-a-given-time/
//
// Given two integer arrays startTime and endTime and given an integer queryTime.
//
// The ith student started doing their homework at the time startTime[i] and finished it at time endTime[i].
//
// Return the number of students doing their homework at time queryTime. More formally, return the number of students where queryTime lays in the interval [startTime[i], endTime[i]] inclusive.
//
// Constraints:
//
// - startTime.length == endTime.length
// - 1 <= startTime.length <= 100
// - 1 <= startTime[i] <= endTime[i] <= 1000
// - 1 <= queryTime <= 1000
package numberofstudentsdoinghomeworkatagiventime

func busyStudent(startTime, endTime []int, queryTime int) int {
	// Approach: Count the intervals whose start and end enclose the query time.
	res := 0
	for i, start := range startTime {
		if start <= queryTime && queryTime <= endTime[i] {
			res++
		}
	}

	return res
}
