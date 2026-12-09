package mostprofitassigningwork

import "testing"

func TestMaxProfitAssignment(t *testing.T) {
	t.Parallel()

	for _, tc := range []struct {
		difficulty []int
		profit     []int
		worker     []int
		want       int
	}{
		// Workers are assigned jobs of difficulty [4,4,6,6] and they get a profit of [20,20,30,30] separately.
		{[]int{2, 4, 6, 8, 10}, []int{10, 20, 30, 40, 50}, []int{4, 5, 6, 7}, 100},
		{[]int{85, 47, 57}, []int{24, 66, 99}, []int{40, 25, 25}, 0},
	} {
		if got := maxProfitAssignment(tc.difficulty, tc.profit, tc.worker); got != tc.want {
			t.Fatalf("maxProfitAssignment(%v, %v, %v) = %v, want %v", tc.difficulty, tc.profit, tc.worker, got, tc.want)
		}
	}
}
