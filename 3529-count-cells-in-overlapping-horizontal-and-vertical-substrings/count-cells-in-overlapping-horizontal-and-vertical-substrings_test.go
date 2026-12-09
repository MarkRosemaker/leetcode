package countcellsinoverlappinghorizontalandverticalsubstrings

import (
	"testing"
)

func TestCountCells(t *testing.T) {
	t.Parallel()

	for _, tc := range []struct {
		grid    [][]byte
		pattern string
		want    int
	}{
		// The pattern "abaca" appears once as a horizontal substring (colored blue) and once as a vertical substring (colored red), intersecting at one cell (colored purple).
		{[][]byte{
			{'a', 'a', 'c', 'c'},
			{'b', 'b', 'b', 'c'},
			{'a', 'a', 'b', 'a'},
			{'c', 'a', 'a', 'c'},
			{'a', 'a', 'c', 'c'},
		}, "abaca", 1},
		// The cells colored above are all part of at least one horizontal and one vertical substring matching the pattern "aba".
		{[][]byte{
			{'c', 'a', 'a', 'a'},
			{'a', 'a', 'b', 'a'},
			{'b', 'b', 'a', 'a'},
			{'a', 'a', 'b', 'a'},
		}, "aba", 4},
		{[][]byte{
			{'a'},
		}, "a", 1},

		{[][]byte{
			{'h', 'h', 'y'},
			{'y', 'y', 'n'},
			{'s', 'y', 'y'},
			{'y', 'y', 'n'},
			{'n', 'n', 'x'},
			{'i', 'l', 'x'},
		}, "yn", 3},
		{[][]byte{
			{'x', 'e'},
			{'e', 't'},
			{'e', 'c'},
			{'y', 'e'},
			{'n', 'c'},
		}, "e", 4},

		{[][]byte{
			{'k', 'k', 'k'},
			{'k', 'k', 'k'},
		}, "kk", 6},
	} {
		if got := countCells(tc.grid, tc.pattern); got != tc.want {
			t.Fatalf("countCells(%q, %q) = %v, want %v", tc.grid, tc.pattern, got, tc.want)
		}
	}
}
