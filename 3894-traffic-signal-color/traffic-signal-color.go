// Package trafficsignalcolor is LeetCode problem 3894, Traffic Signal Color.
//
// Return the color of a traffic signal from its remaining time.
//
// https://leetcode.com/problems/traffic-signal-color/
//
// You are given an integer timer representing the remaining time (in seconds) on a traffic signal.
//
// The signal follows these rules:
//
// - If timer == 0, the signal is "Green"
// - If timer == 30, the signal is "Orange"
// - If 30 < timer <= 90, the signal is "Red"
//
// Return the current state of the signal. If none of the above conditions are met, return "Invalid".
//
// Constraints:
//
// - 0 <= timer <= 1000
package trafficsignalcolor

func trafficSignal(timer int) string {
	// Approach: Use a switch on the timer value to map it to its signal color.
	switch timer {
	case 0:
		return "Green"
	case 30:
		return "Orange"
	default:
		if 30 < timer && timer <= 90 {
			return "Red"
		}

		return "Invalid"
	}
}
