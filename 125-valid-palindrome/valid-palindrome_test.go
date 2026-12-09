package validpalindrome

import (
	"testing"
)

func TestIsPalindrome(t *testing.T) {
	t.Parallel()

	for _, tc := range []struct {
		s    string
		want bool
	}{
		// Explanation: "amanaplanacanalpanama" is a palindrome.
		{"A man, a plan, a canal: Panama", true},
		// Explanation: "raceacar" is not a palindrome.
		{"race a car", false},
		// Explanation: s is an empty string "" after removing non-alphanumeric characters.
		// Since an empty string reads the same forward and backward, it is a palindrome.
		{" ", true},
	} {
		if got := isPalindrome(tc.s); got != tc.want {
			t.Fatalf("isPalindrome(%v) = %v, want %v", tc.s, got, tc.want)
		}
	}
}
