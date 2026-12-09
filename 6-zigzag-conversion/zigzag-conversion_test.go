package zigzagconversion

import "testing"

func TestConvert(t *testing.T) {
	t.Parallel()

	for _, tc := range []struct {
		s       string
		numRows int
		want    string
	}{
		{"PAYPALISHIRING", 3, "PAHNAPLSIIGYIR"},
		// Explanation:
		// P     I    N
		// A   L S  I G
		// Y A   H R
		// P     I
		{"PAYPALISHIRING", 4, "PINALSIGYAHRPI"},
		{"A", 1, "A"},
		{"AB", 1, "AB"},
	} {
		if got := convert(tc.s, tc.numRows); got != tc.want {
			t.Fatalf("convert(%q, %v) = %q, want %q", tc.s, tc.numRows, got, tc.want)
		}

		if got := convert2(tc.s, tc.numRows); got != tc.want {
			t.Fatalf("convert(%q, %v) = %q, want %q", tc.s, tc.numRows, got, tc.want)
		}
	}
}
