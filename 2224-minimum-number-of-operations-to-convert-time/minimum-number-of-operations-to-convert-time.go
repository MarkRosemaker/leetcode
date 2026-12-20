// Package minimumnumberofoperationstoconverttime is LeetCode problem 2224, Minimum Number of Operations to Convert Time.
//
// Return the minimum number of 1, 5, 15 and 60 minute steps to convert one time into another.
//
// https://leetcode.com/problems/minimum-number-of-operations-to-convert-time/
//
// You are given two strings current and correct representing two 24-hour times.
//
// 24-hour times are formatted as "HH:MM", where HH is between 00 and 23, and MM is between 00 and 59. The earliest 24-hour time is 00:00, and the latest is 23:59.
//
// In one operation you can increase the time current by 1, 5, 15, or 60 minutes. You can perform this operation any number of times.
//
// Return the minimum number of operations needed to convert current to correct.
//
// Constraints:
//
// - current and correct are in the format "HH:MM"
// - current <= correct
package minimumnumberofoperationstoconverttime

import (
	"strconv"
	"strings"
)

func convertTime(current, correct string) int {
	// Approach: Convert both times to minutes and greedily take as many steps of 60, 15, 5 and then 1 as fit.
	diff := parseTime(correct) - parseTime(current)

	ops := 0
	for _, v := range []int{60, 15, 5, 1} {
		ops += diff / v
		diff %= v
	}

	return ops
}

// parseTime converts a time string to minutes.
func parseTime(ts string) int {
	// t, _ := time.Parse("15:04", ts)
	// return t.Minute() + t.Hour()*60
	split := strings.Split(ts, ":")

	// error would violate constraints
	hours, _ := strconv.Atoi(split[0])
	minutes, _ := strconv.Atoi(split[1])

	return hours*60 + minutes
}
