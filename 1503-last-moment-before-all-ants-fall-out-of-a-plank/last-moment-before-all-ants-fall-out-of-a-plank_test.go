package lastmomentbeforeallantsfalloutofaplank

import (
	"slices"
	"testing"
)

func TestGetLastMoment(t *testing.T) {
	t.Parallel()

	for _, tc := range []struct {
		n     int
		left  []int
		right []int
		want  int
	}{
		// In the image above:
		// -The ant at index 0 is named A and going to the right.
		// -The ant at index 1 is named B and going to the right.
		// -The ant at index 3 is named C and going to the left.
		// -The ant at index 4 is named D and going to the left.
		// Note that the last moment when an ant was on the plank is t = 4 second, after that it falls imediately out of the plank. (i.e. We can say that at t = 4.0000000001, there is no ants on the plank).
		{4, []int{4, 3}, []int{0, 1}, 4},
		// All ants are going to the right, the ant at index 0 needs 7 seconds to fall.
		{7, []int{}, []int{0, 1, 2, 3, 4, 5, 6, 7}, 7},
		// All ants are going to the left, the ant at index 7 needs 7 seconds to fall.
		{7, []int{0, 1, 2, 3, 4, 5, 6, 7}, []int{}, 7},
		// At t = 1 second, both ants will be at the same intial position but with different direction.
		{9, []int{5}, []int{4}, 5},
		{6, []int{6}, []int{0}, 6},
	} {
		if got := getLastMoment(tc.n,
			slices.Clone(tc.left), slices.Clone(tc.right)); got != tc.want {
			t.Fatalf("getLastMoment(%v, %v, %v) = %v, want %v", tc.n, tc.left, tc.right, got, tc.want)
		}
	}
}
