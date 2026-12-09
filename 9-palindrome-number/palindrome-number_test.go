package palindromenumber

import "testing"

func TestIsPalindrome(t *testing.T) {
	t.Parallel()

	for _, tc := range []struct {
		x    int
		want bool
	}{
		{121, true},
		// From left to right, it reads -121. From right to left, it becomes 121-. Therefore it is not a palindrome.
		{-121, false},
		// Reads 01 from right to left. Therefore it is not a palindrome.
		{10, false},
		{-101, false},

		{0, true},
	} {
		if got := isPalindrome(tc.x); got != tc.want {
			t.Fatalf("isPalindrome(%v) = %v, want %v", tc.x, got, tc.want)
		}
	}
}
