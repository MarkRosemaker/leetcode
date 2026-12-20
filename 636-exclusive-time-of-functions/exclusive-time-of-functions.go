// Package exclusivetimeoffunctions is LeetCode problem 636, Exclusive Time of Functions.
//
// Return the exclusive time of each function from the start and end logs of a single-threaded CPU.
//
// https://leetcode.com/problems/exclusive-time-of-functions/
//
// On a single-threaded CPU, we execute a program containing n functions. Each function has a unique ID between 0 and n - 1.
//
// Function calls are stored in a call stack (https://en.wikipedia.org/wiki/Call_stack): when a function call starts, its ID is pushed onto the stack, and when a function call ends, its ID is popped off the stack. The function whose ID is at the top of the stack is the current function being executed. Each time a function starts or ends, we write a log with the ID, whether it started or ended, and the timestamp.
//
// You are given a list logs, where logs[i] represents the i^th log message formatted as a string "{function_id}:{"start" | "end"}:{timestamp}". For example, "0:start:3" means a function call with function ID 0 started at the beginning of timestamp 3, and "1:end:2" means a function call with function ID 1 ended at the end of timestamp 2. Note that a function can be called multiple times, possibly recursively.
//
// A function's exclusive time is the sum of execution times for all function calls in the program. For example, if a function is called twice, one call executing for 2 time units and another call executing for 1 time unit, the exclusive time is 2 + 1 = 3.
//
// Return the exclusive time of each function in an array, where the value at the i^th index represents the exclusive time for the function with ID i.
//
// Constraints:
//
// - 1 <= n <= 100
// - 2 <= logs.length <= 500
// - 0 <= function_id < n
// - 0 <= timestamp <= 10^9
// - No two start events will happen at the same timestamp.
// - No two end events will happen at the same timestamp.
// - Each function has an "end" log for each "start" log.
package exclusivetimeoffunctions

import (
	"strconv"
	"strings"
)

func exclusiveTime(n int, logs []string) []int {
	// Approach: Keep a stack of running functions, adding end times and subtracting start times to accumulate each one's exclusive time.
	execTime := make([]int, n)
	stack := []int{}

	for _, log := range logs {
		split := strings.Split(log, ":")
		id, _ := strconv.Atoi(split[0])
		ts, _ := strconv.Atoi(split[2])

		if split[1] == "start" {
			if len(stack) > 0 {
				// Block the execution of the last program,
				// add end time to the execution time
				execTime[stack[len(stack)-1]] += ts
			}

			// Proactively subtract the start time of the current program
			execTime[id] -= ts

			// Add the program to the stack
			stack = append(stack, id)

			continue
		}

		ts++

		// Add end time to the execution time
		execTime[id] += ts

		// Remove the program from the stack
		stack = stack[:len(stack)-1]

		// Continue program that is on the stack
		if len(stack) > 0 {
			execTime[stack[len(stack)-1]] -= ts
		}
	}

	return execTime
}
