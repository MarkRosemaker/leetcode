package decodeways

import "testing"

func TestNumDecodings(t *testing.T) {
	t.Parallel()

	for _, tc := range []struct {
		s    string
		want int
	}{
		// "12" could be decoded as "AB" (1 2) or "L" (12).
		{"12", 2},
		// "226" could be decoded as "BZ" (2 26), "VF" (22 6), or "BBF" (2 2 6).
		{"226", 3},
		// There is no character that is mapped to a number starting with 0.
		// The only valid mappings with 0 are 'J' -> "10" and 'T' -> "20", neither of which start with 0.
		// Hence, there are no valid ways to decode this since all digits need to be mapped.
		{"0", 0},
		// "06" cannot be mapped to "F" because of the leading zero ("6" is different from "06").
		{"06", 0},

		{"27", 1},
		{"10", 1},
		{"20", 1},
		{"30", 0},
		{"111111111111111111111111111111111111111111111", 1836311903},
	} {
		if got := numDecodings(tc.s); got != tc.want {
			t.Fatalf("numDecodings(%q) = %v, want %v", tc.s, got, tc.want)
		}
	}
}
