package courseschedule

import "testing"

func TestCanFinish(t *testing.T) {
	t.Parallel()

	for _, tc := range []struct {
		numCourses    int
		prerequisites [][]int
		want          bool
	}{
		// There are a total of 2 courses to take.
		// To take course 1 you should have finished course 0. So it is possible.
		{2, [][]int{{1, 0}}, true},
		// There are a total of 2 courses to take.
		// To take course 1 you should have finished course 0, and to take course 0 you should also have finished course 1. So it is impossible.
		{2, [][]int{{1, 0}, {0, 1}}, false},
	} {
		if got := canFinish(tc.numCourses, tc.prerequisites); got != tc.want {
			t.Fatalf("canFinish(%v, %v) = %v, want %v", tc.numCourses, tc.prerequisites, got, tc.want)
		}
	}
}
