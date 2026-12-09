package pathcrossing

import "testing"

func TestIsPathCrossing(t *testing.T) {
	t.Parallel()

	for _, tc := range []struct {
		path string
		want bool
	}{
		// Notice that the path doesn't cross any point more than once.
		{"NES", false},
		// Notice that the path visits the origin twice.
		{"NESWW", true},
		{"SN", true},
		{"W", false},
	} {
		if got := isPathCrossing(tc.path); got != tc.want {
			t.Fatalf("isPathCrossing(%q) = %v, want %v", tc.path, got, tc.want)
		}
	}
}
