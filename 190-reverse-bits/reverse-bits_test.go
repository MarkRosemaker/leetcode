package reversebits

import (
	"testing"
)

func TestReverseBits(t *testing.T) {
	t.Parallel()

	for _, tc := range []struct {
		num  uint32
		want uint32
	}{
		// The input binary string 00000010100101000001111010011100 represents the unsigned integer 43261596, so return 964176192 which its binary representation is 00111001011110000010100101000000.
		{0b00000010100101000001111010011100, 0b00111001011110000010100101000000},
		// The input binary string 11111111111111111111111111111101 represents the unsigned integer 4294967293, so return 3221225471 which its binary representation is 10111111111111111111111111111111.
		{0b11111111111111111111111111111101, 0b10111111111111111111111111111111},
	} {
		if got := reverseBits(tc.num); got != tc.want {
			t.Fatalf("reverseBits(%032b) = %032b, want %032b", tc.num, got, tc.want)
		}
	}
}
