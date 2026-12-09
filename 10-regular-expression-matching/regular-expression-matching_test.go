package regularexpressionmatching

import "testing"

func TestIsMatch(t *testing.T) {
	t.Parallel()

	for _, tc := range []struct {
		s    string
		p    string
		want bool
	}{
		// "a" does not match the entire string "aa".
		{"aa", "a", false},
		// '*' means zero or more of the preceding element, 'a'. Therefore, by repeating 'a' once, it becomes "aa".
		{"aa", "a*", true},
		// ".*" means "zero or more (*) of any character (.)".
		{"ab", ".*", true},
		// c can be repeated 0 times, a can be repeated 1 time. Therefore, it matches "aab".
		{"aab", "c*a*b", true},
		{"mississippi", "mis*is*p*.", false},
		{"ab", ".*c", false},
		{"aabcbcbcaccbcaabc", ".*a*aa*.*b*.c*.*a*", true},

		{"a", ".", true},
		{"ab", ".a", false},
		{"ab", "ab", true},
		{"ab", "ab*", true},
		{"ab", "abcd*", false},
		{"ab", "bac*", false},
		{"ab", "a*", false},
		{"a", "ab*a", false},

		// !isMatchNoStar(s[:idx-1], p[:idx-1])
	} {
		if got := isMatch(tc.s, tc.p); got != tc.want {
			t.Fatalf("isMatch(%q, %q) = %v, want %v", tc.s, tc.p, got, tc.want)
		}
	}
}
