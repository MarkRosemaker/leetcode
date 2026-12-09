package numbersatmostngivendigitset

import "testing"

func TestAtMostNGivenDigitSet(t *testing.T) {
	t.Parallel()

	for _, tc := range []struct {
		digits []string
		n      int
		want   int
	}{
		// The 20 numbers that can be written are:
		// 1, 3, 5, 7, 11, 13, 15, 17, 31, 33, 35, 37, 51, 53, 55, 57, 71, 73, 75, 77.
		{[]string{"1", "3", "5", "7"}, 100, 20},
		// We can write 3 one digit numbers, 9 two digit numbers, 27 three digit numbers,
		// 81 four digit numbers, 243 five digit numbers, 729 six digit numbers,
		// 2187 seven digit numbers, 6561 eight digit numbers, and 19683 nine digit numbers.
		// In total, this is 29523 integers that can be written using the digits array.
		{[]string{"1", "4", "9"}, 1000000000, 29523},
		{[]string{"7"}, 8, 1},

		{[]string{"3", "5"}, 4, 1},
		{[]string{"5", "7", "8"}, 59, 6},
		{[]string{"3", "4", "5", "6"}, 64, 18},
	} {
		if got := atMostNGivenDigitSet(tc.digits, tc.n); got != tc.want {
			t.Fatalf("atMostNGivenDigitSet(%v, %v) = %v, want %v", tc.digits, tc.n, got, tc.want)
		}
	}
}
