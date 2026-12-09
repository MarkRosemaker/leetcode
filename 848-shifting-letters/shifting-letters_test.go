package shiftingletters

import "testing"

func TestShiftingLetters(t *testing.T) {
	t.Parallel()

	for _, tc := range []struct {
		s      string
		shifts []int
		want   string
	}{
		// We start with "abc".
		// After shifting the first 1 letters of s by 3, we have "dbc".
		// After shifting the first 2 letters of s by 5, we have "igc".
		// After shifting the first 3 letters of s by 9, we have "rpl", the answer.
		{"abc", []int{3, 5, 9}, "rpl"},
		{"aaa", []int{1, 2, 3}, "gfd"},
		{"xrdofd", []int{70, 41, 71, 72, 73, 84}, "surjgj"},
	} {
		if got := shiftingLetters(tc.s, tc.shifts); got != tc.want {
			t.Fatalf("shiftingLetters(%q, %v) = %q, want %q", tc.s, tc.shifts, got, tc.want)
		}
	}
}
