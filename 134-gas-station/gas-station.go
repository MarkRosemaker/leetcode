// Package gasstation is LeetCode problem 134, Gas Station.
//
// Return the gas station from which a car can travel around the circuit once, or -1.
//
// https://leetcode.com/problems/gas-station/
//
// There are n gas stations along a circular route, where the amount of gas at the i^th station is gas[i].
//
// You have a car with an unlimited gas tank and it costs cost[i] of gas to travel from the i^th station to its next (i + 1)^th station. You begin the journey with an empty tank at one of the gas stations.
//
// Given two integer arrays gas and cost, return the starting gas station's index if you can travel around the circuit once in the clockwise direction, otherwise return -1. If there exists a solution, it is guaranteed to be unique.
//
// Constraints:
//
// - n == gas.length == cost.length
// - 1 <= n <= 10^5
// - 0 <= gas[i], cost[i] <= 10^4
// - The input is generated such that the answer is unique.
package gasstation

func canCompleteCircuit(gas, cost []int) int {
	// Approach: Start from the end and move the start backward whenever the running tank goes negative, giving up if it meets the current index.
	n := len(gas)

	start := n
	tank := 0
	for i := range start {
		// fill up with gas
		tank += gas[i]

		// travel to next station
		tank -= cost[i]

		for tank < 0 {
			// we should have started earlier
			start--
			if start == i {
				return -1 // no valid solution, tank always negative at some points
			}

			// earlier start possibly makes the tank non-negative
			// otherwise we need to start even sooner
			tank += gas[start] - cost[start]
		}
	}

	return start % n
}
