package reversewordsinastring

import "testing"

func TestReverseWords(t *testing.T) {
	t.Parallel()

	for _, tc := range []struct {
		s    string
		want string
	}{
		{"the sky is blue", "blue is sky the"},
		// Your reversed string should not contain leading or trailing spaces.
		{"  hello world  ", "world hello"},
		// You need to reduce multiple spaces between two words to a single space in the reversed string.
		{"a good   example", "example good a"},
		{"  Bob    Loves  Alice   ", "Alice Loves Bob"},
		{"Alice does not even like bob", "bob like even not does Alice"},
	} {
		if got := reverseWords(tc.s); got != tc.want {
			t.Fatalf("reverseWords(%q) = %q, want %q", tc.s, got, tc.want)
		}

		if got := reverseWords2(tc.s); got != tc.want {
			t.Fatalf("reverseWords2(%q) = %q, want %q", tc.s, got, tc.want)
		}
	}
}
