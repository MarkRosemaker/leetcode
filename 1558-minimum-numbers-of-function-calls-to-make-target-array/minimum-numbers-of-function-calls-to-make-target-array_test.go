package minimumnumbersoffunctioncallstomaketargetarray

import "testing"

func TestMinOperations(t *testing.T) {
	t.Parallel()

	for _, tc := range []struct {
		nums []int
		want int
	}{
		// Increment by 1 (second element): [0, 0] to get [0, 1] (1 operation).
		// Double all the elements: [0, 1] -> [0, 2] -> [0, 4] (2 operations).
		// Increment by 1 (both elements)  [0, 4] -> [1, 4] -> [1, 5] (2 operations).
		// Total of operations: 1 + 2 + 2 = 5.
		{[]int{1, 5}, 5},
		// Increment by 1 (both elements) [0, 0] -> [0, 1] -> [1, 1] (2 operations).
		// Double all the elements: [1, 1] -> [2, 2] (1 operation).
		// Total of operations: 2 + 1 = 3.
		{[]int{2, 2}, 3},
		// (initial)[0,0,0] -> [1,0,0] -> [1,0,1] -> [2,0,2] -> [2,1,2] -> [4,2,4] -> [4,2,5](nums).
		{[]int{4, 2, 5}, 6},
		{[]int{3, 2, 2, 4}, 7},
		{[]int{2, 4, 8, 16}, 8},

		{[]int{0}, 0},
	} {
		if got := minOperations(tc.nums); got != tc.want {
			t.Fatalf("minOperations(%v) = %v, want %v", tc.nums, got, tc.want)
		}

		if got := minOperations2(tc.nums); got != tc.want {
			t.Fatalf("minOperations(%v) = %v, want %v", tc.nums, got, tc.want)
		}
	}
}
