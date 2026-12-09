package longestcommonprefix

import "testing"

func TestLongestCommonPrefix(t *testing.T) {
	t.Parallel()

	for _, tc := range []struct {
		strs []string
		want string
	}{
		{[]string{"flower", "flow", "flight"}, "fl"},
		// There is no common prefix among the input strings.
		{[]string{"dog", "racecar", "car"}, ""},
		{[]string{"ab", "a"}, "a"},
	} {
		if got := longestCommonPrefix(tc.strs); got != tc.want {
			t.Fatalf("longestCommonPrefix(%v) = %q, want %q", tc.strs, got, tc.want)
		}
	}
}
