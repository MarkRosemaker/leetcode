package numberofstudentsdoinghomeworkatagiventime

import "testing"

func TestBusyStudent(t *testing.T) {
	t.Parallel()

	for _, tc := range []struct {
		startTime []int
		endTime   []int
		queryTime int
		want      int
	}{
		// We have 3 students where:
		// The first student started doing homework at time 1 and finished at time 3 and wasn't doing anything at time 4.
		// The second student started doing homework at time 2 and finished at time 2 and also wasn't doing anything at time 4.
		// The third student started doing homework at time 3 and finished at time 7 and was the only student doing homework at time 4.
		{[]int{1, 2, 3}, []int{3, 2, 7}, 4, 1},
		// The only student was doing their homework at the queryTime.
		{[]int{4}, []int{4}, 4, 1},
		{[]int{4}, []int{4}, 5, 0},
		{[]int{1, 1, 1, 1}, []int{1, 3, 2, 4}, 7, 0},
		{[]int{9, 8, 7, 6, 5, 4, 3, 2, 1}, []int{10, 10, 10, 10, 10, 10, 10, 10, 10}, 5, 5},
	} {
		if got := busyStudent(tc.startTime, tc.endTime, tc.queryTime); got != tc.want {
			t.Fatalf("busyStudent(%v, %v, %v) = %v, want %v", tc.startTime, tc.endTime, tc.queryTime, got, tc.want)
		}
	}
}
