package minimumcostfortickets

import (
	"testing"
)

func TestMincostTickets(t *testing.T) {
	t.Parallel()

	for _, tc := range []struct {
		days  []int
		costs []int
		want  int
	}{
		// Explanation: For example, here is one way to buy passes that lets you travel your travel plan:
		// On day 1, you bought a 1-day pass for costs[0] = $2, which covered day 1.
		// On day 3, you bought a 7-day pass for costs[1] = $7, which covered days 3, 4, ..., 9.
		// On day 20, you bought a 1-day pass for costs[0] = $2, which covered day 20.
		// In total, you spent $11 and covered all the days of your travel.
		{[]int{1, 4, 6, 7, 8, 20}, []int{2, 7, 15}, 11},
		// Explanation: For example, here is one way to buy passes that lets you travel your travel plan:
		// On day 1, you bought a 30-day pass for costs[2] = $15 which covered days 1, 2, ..., 30.
		// On day 31, you bought a 1-day pass for costs[0] = $2 which covered day 31.
		// In total, you spent $17 and covered all the days of your travel.
		{[]int{1, 2, 3, 4, 5, 6, 7, 8, 9, 10, 30, 31}, []int{2, 7, 15}, 17},
		{[]int{1, 2, 4, 5, 6, 7, 8, 9, 10, 11, 12, 13, 14, 15, 16, 17, 18, 20, 21, 24, 25, 27, 28, 29, 30, 31, 34, 37, 38, 39, 41, 43, 44, 45, 47, 48, 49, 54, 57, 60, 62, 63, 66, 69, 70, 72, 74, 76, 78, 80, 81, 82, 83, 84, 85, 88, 89, 91, 93, 94, 97, 99}, []int{9, 38, 134}, 423},
		{[]int{1, 4, 6, 9, 10, 11, 12, 13, 14, 15, 16, 17, 18, 20, 21, 22, 23, 27, 28}, []int{3, 13, 45}, 44},
	} {
		if got := mincostTickets(tc.days, tc.costs); got != tc.want {
			t.Fatalf("mincostTickets(%v, %v) = %v, want %v", tc.days, tc.costs, got, tc.want)
		}
	}
}
