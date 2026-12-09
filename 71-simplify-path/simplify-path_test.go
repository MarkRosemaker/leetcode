package simplifypath

import "testing"

func TestSimplifyPath(t *testing.T) {
	t.Parallel()

	for _, tc := range []struct {
		path string
		want string
	}{
		// Note that there is no trailing slash after the last directory name.
		{"/home/", "/home"},
		// Going one level up from the root directory is a no-op, as the root level is the highest level you can go.
		{"/../", "/"},
		// In the canonical path, multiple consecutive slashes are replaced by a single one.
		{"/home//foo/", "/home/foo"},
		{"/a/./b/../../c/", "/c"},
	} {
		if got := simplifyPath(tc.path); got != tc.want {
			t.Fatalf("simplifyPath(%q) = %q, want %q", tc.path, got, tc.want)
		}
	}
}
