package grumpybookstoreowner

import "testing"

func TestMaxSatisfied(t *testing.T) {
	t.Parallel()

	for _, tc := range []struct {
		customers []int
		grumpy    []int
		minutes   int
		want      int
	}{
		// The bookstore owner keeps themselves not grumpy for the last 3 minutes.
		// The maximum number of customers that can be satisfied = 1 + 1 + 1 + 1 + 7 + 5 = 16.
		{[]int{1, 0, 1, 2, 1, 1, 7, 5}, []int{0, 1, 0, 1, 0, 1, 0, 1}, 3, 16},
		{[]int{1}, []int{0}, 1, 1},
	} {
		if got := maxSatisfied(tc.customers, tc.grumpy, tc.minutes); got != tc.want {
			t.Fatalf("maxSatisfied(%v, %v, %v) = %v, want %v", tc.customers, tc.grumpy, tc.minutes, got, tc.want)
		}
	}
}
