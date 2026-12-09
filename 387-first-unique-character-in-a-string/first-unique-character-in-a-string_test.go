package firstuniquecharacterinastring

import "testing"

func TestFirstUniqChar(t *testing.T) {
	t.Parallel()

	for _, tc := range []struct {
		s    string
		want int
	}{
		{"leetcode", 0},
		{"loveleetcode", 2},
		{"aabb", -1},
	} {
		if got := firstUniqChar(tc.s); got != tc.want {
			t.Fatalf("firstUniqChar(%q) = %v, want %v", tc.s, got, tc.want)
		}
	}
}
