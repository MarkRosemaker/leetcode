package substringwithconcatenationofallwords

import (
	"slices"
	"testing"
)

func TestFindSubstring(t *testing.T) {
	t.Parallel()

	for _, tc := range []struct {
		s     string
		words []string
		want  []int
	}{
		// Substrings starting at index 0 and 9 are "barfoo" and "foobar" respectively.
		// The output order does not matter, returning [9,0] is fine too.
		{"barfoothefoobarman", []string{"foo", "bar"}, []int{0, 9}},
		{"wordgoodgoodgoodbestword", []string{"word", "good", "best", "word"}, []int{}},
		{"barfoofoobarthefoobarman", []string{"bar", "foo", "the"}, []int{6, 9, 12}},
	} {
		got := findSubstring(tc.s, tc.words)
		slices.Sort(got)

		if !slices.Equal(got, tc.want) {
			t.Fatalf("findSubstring(%q, %q) = %v, want %v", tc.s, tc.words, got, tc.want)
		}
	}
}
