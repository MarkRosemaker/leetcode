// Package climbingstairs is LeetCode problem 70, Climbing Stairs.
//
// Determine the number of distinct ways to climb a staircase with n steps, where each step can be either 1 or 2 steps.
//
// https://leetcode.com/problems/climbing-stairs/
//
// You are climbing a staircase. It takes n steps to reach the top.
//
// Each time you can either climb 1 or 2 steps. In how many distinct ways can you climb to the top?
//
// Constraints:
//
// - 1 <= n <= 45
package climbingstairs

const maxN = 45

func climbStairs(n int) int {
	// Approach: Use a precomputed Fibonacci sequence to determine the number of ways to climb n stairs.
	// it's a fibonacci sequence
	// because climbing n stairs is equal to:
	// - climbing n-2 stairs and making a big step plus
	// - climbing n-1 stairs and making a small step
	return fibonacci[n]
}

var fibonacci [maxN + 1]int = func() [maxN + 1]int {
	cur, prev := 1, 1
	res := [maxN + 1]int{1, 1}

	for i := range maxN - 1 {
		cur, prev = cur+prev, cur
		res[i+2] = cur
	}

	return res
}()
