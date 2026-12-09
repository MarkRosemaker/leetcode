package numbercomplement

import "testing"

func TestFindComplement(t *testing.T) {
	t.Parallel()

	for _, tc := range []struct {
		num  int
		want int
	}{
		// The binary representation of 5 is 101 (no leading zero bits), and its complement is 010. So you need to output 2.
		{5, 2},
		// The binary representation of 1 is 1 (no leading zero bits), and its complement is 0. So you need to output 0.
		{1, 0},

		{0, 1},
	} {
		if got := findComplement(tc.num); got != tc.want {
			t.Fatalf("findComplement(%v) = %v, want %v", tc.num, got, tc.want)
		}
	}
}
