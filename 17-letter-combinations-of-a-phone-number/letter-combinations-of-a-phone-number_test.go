package lettercombinationsofaphonenumber

import (
	"slices"
	"testing"
)

func TestLetterCombinations(t *testing.T) {
	t.Parallel()

	for _, tc := range []struct {
		digits string
		want   []string
	}{
		{"23", []string{"ad", "ae", "af", "bd", "be", "bf", "cd", "ce", "cf"}},
		{"", []string{}},
		{"2", []string{"a", "b", "c"}},
		{"234", []string{
			"adg", "adh", "adi", "aeg", "aeh", "aei", "afg", "afh", "afi",
			"bdg", "bdh", "bdi", "beg", "beh", "bei", "bfg", "bfh", "bfi",
			"cdg", "cdh", "cdi", "ceg", "ceh", "cei", "cfg", "cfh", "cfi",
		}},
		{"7", []string{"p", "q", "r", "s"}},
		{"8", []string{"t", "u", "v"}},
		{"9", []string{"w", "x", "y", "z"}},
	} {
		got := letterCombinations(tc.digits)
		if !slices.Equal(got, tc.want) {
			t.Fatalf("letterCombinations(%q) = %#v, want %#v", tc.digits, got, tc.want)
		}
	}
}
