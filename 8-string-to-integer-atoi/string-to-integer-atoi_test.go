package stringtointegeratoi

import (
	"testing"
)

func TestMyAtoi(t *testing.T) {
	t.Parallel()

	for _, tc := range []struct {
		s    string
		want int
	}{
		// Explanation:
		// The underlined characters are what is read in and the caret is the current reader position.
		// Step 1: "42" (no characters read because there is no leading whitespace)
		//          ^
		// Step 2: "42" (no characters read because there is neither a '-' nor '+')
		//          ^
		// Step 3: "42" ("42" is read in)
		{"42", 42},
		// Explanation:
		// Step 1: "   -042" (leading whitespace is read and ignored)
		//             ^
		// Step 2: "   -042" ('-' is read, so the result should be negative)
		//              ^
		// Step 3: "   -042" ("042" is read in, leading zeros ignored in the result)
		{" -042", -42},
		// Explanation:
		// Step 1: "1337c0d3" (no characters read because there is no leading whitespace)
		//          ^
		// Step 2: "1337c0d3" (no characters read because there is neither a '-' nor '+')
		//          ^
		// Step 3: "1337c0d3" ("1337" is read in; reading stops because the next character is a non-digit)
		//             ^
		{"1337c0d3", 1337},
		// Explanation:
		// Step 1: "0-1" (no characters read because there is no leading whitespace)
		// 			^
		// Step 2: "0-1" (no characters read because there is neither a '-' nor '+')
		// 			^
		// Step 3: "0-1" ("0" is read in; reading stops because the next character is a non-digit)
		// 			 ^
		{"0-1", 0},
		// Explanation:
		// Reading stops at the first non-digit character 'w'.
		{"words and 987", 0},

		{"-91283472332", -2147483648},
		{"21474836460", 2147483647},
		{"9223372036854775808", 2147483647},

		{" ", 0},
		{" +3", 3},
	} {
		if got := myAtoi(tc.s); got != tc.want {
			t.Fatalf("myAtoi(%q) = %v, want %v", tc.s, got, tc.want)
		}
	}
}
