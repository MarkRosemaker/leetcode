package numberof1bits

import "testing"

func TestHammingWeight(t *testing.T) {
	t.Parallel()

	for _, tc := range []struct {
		num  int
		want int
	}{
		// The input binary string 00000000000000000000000000001011 has a total of three '1' bits.
		{0b00000000000000000000000000001011, 3},
		// The input binary string 00000000000000000000000010000000 has a total of one '1' bit.
		{0b00000000000000000000000010000000, 1},
		// The input binary string 11111111111111111111111111111101 has a total of thirty one '1' bits.
		{0b11111111111111111111111111111101, 31},
	} {
		if got := hammingWeight(tc.num); got != tc.want {
			t.Fatalf("hammingWeight(%032b) = %v, want %v", tc.num, got, tc.want)
		}
	}
}
