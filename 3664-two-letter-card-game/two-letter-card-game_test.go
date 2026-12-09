package twolettercardgame

import (
	"testing"
)

func TestFoo(t *testing.T) {
	t.Parallel()

	for _, tc := range []struct {
		cards []string
		x     byte
		want  int
	}{
		// Explanation:
		// On the first turn, select and remove cards "ab" and "ac", which are compatible because they differ at only index 1.
		// On the second turn, select and remove cards "aa" and "ba", which are compatible because they differ at only index 0.
		// Because there are no more compatible pairs, the total score is 2.
		{[]string{"aa", "ab", "ba", "ac"}, 'a', 2},
		// Explanation:
		// On the first turn, select and remove cards "aa" and "ba".
		// Because there are no more compatible pairs, the total score is 1.
		{[]string{"aa", "ab", "ba"}, 'a', 1},
		// Explanation:
		// The only cards that contain the character 'b' are "ab" and "ba". However, they differ in both indices, so they are not compatible. Thus, the output is 0.
		{[]string{"aa", "ab", "ba", "ac"}, 'b', 0},

		{[]string{"ba", "ab"}, 'b', 0},

		{[]string{"ab", "aa", "ab", "bc", "cc", "bc", "bb", "ac", "bc", "bc", "aa", "aa", "ba", "bc", "cb", "ba", "ac", "bb", "cb", "ac", "cb", "cb", "ba", "bc", "ca", "ba", "bb", "cc", "cc", "ca", "ab", "bb", "bc", "ba", "ac", "bc", "ac", "ac", "bc", "bb", "bc", "ac", "bc", "aa", "ba", "cc", "ac", "bb", "ba", "bb"}, 'b', 16},

		{[]string{"bj", "ee", "ib", "jd", "fg", "eh", "be", "aj", "ha", "ii", "ab", "fb", "gh", "bc", "hc", "ie", "ha", "he", "he", "ii", "ae", "he", "ad", "ce", "da", "hh", "gd", "gg", "de", "bh", "ed", "fi", "ce", "bh", "ih", "ac", "be", "ag", "hh", "hh", "bd", "ef", "cf", "dj", "ef", "ca", "hd", "eh", "ca", "ba", "fb", "bj", "cb", "fe", "de", "ha", "fj", "ah", "gb", "dc", "ej", "cb", "ag", "bf", "cc", "bg", "dh", "fb", "ch", "cg", "af", "fd", "hj", "ha", "fg", "gd", "hc", "dj", "cb", "fe", "gd", "fj", "bi", "jj", "de", "ac", "cf", "bd", "eh", "di", "ic", "gd", "jj", "je", "bj", "ah", "gd", "da", "ch", "gg"}, 'd', 11},
		{[]string{"bb", "aa", "ba", "bb", "ab", "bb", "ab", "bb", "bb", "bb"}, 'b', 3},

		{[]string{"cf", "ec", "ej", "di", "fi", "ea", "ad", "bb", "jf", "ga", "gg", "if", "ae", "fc", "bj", "bb", "ja", "gb", "id", "ii", "da", "fe", "ei", "gb", "ai", "hd", "jg", "df", "ej", "dg", "ce", "hj", "ha", "ih", "ja", "ag", "ah", "fa", "fd", "gh", "ba", "bj", "hh", "hj", "ci", "gi", "eb", "gb", "jg", "ag", "hi", "ai", "bi", "de", "ge", "ah", "fj", "ij", "hi", "je", "ci", "bf", "aa", "ah", "dj", "ai", "ij", "bi", "bf", "bb", "gg", "gh", "ef", "if", "ia", "id", "dg", "bj", "ci", "eb", "if", "ac", "ce", "df", "aa", "ai", "dg", "fa", "eh", "dj", "hh", "fc", "hj", "id", "fh", "jb", "ie", "ji", "dh", "bj", "dg", "jj", "ga", "ai", "id", "de", "cj", "gh", "jd", "ea", "aj", "bf", "bf", "aj", "bg", "dj", "hj", "ci", "bf", "ci", "gc", "ec", "bd", "ga", "gi", "ih", "cc", "dj", "ch", "ja", "ei", "di", "id", "ji", "ie", "ba", "ad", "ab", "ce", "gg", "he", "ga", "gj", "hb", "bb", "ad", "ah", "bc", "jb", "hb", "jj", "gj", "di", "fh", "hc", "ii", "ab", "cb", "fg", "ah", "fb", "bi", "ij", "ec", "hf", "hh", "jc", "cc", "ed", "cg", "hg", "ae", "ae", "hi", "aa", "ic", "ee", "ig", "bf", "ci", "ee", "ge", "ea", "fi", "gi", "fd", "ji", "aj", "ai", "ce", "hb", "je", "fh", "ba", "jh", "ag", "jd", "gb", "ad", "gd", "dg", "bi", "if", "ei", "ad", "ec", "jc", "cb", "ee", "ag", "eh", "ag", "hj", "jc", "ic", "af", "jh", "he", "gd", "ia", "ea", "ca", "be", "fb", "db", "fa", "ji", "ci", "di", "ce", "ca", "gf", "ai", "fe", "bf", "gh", "ah", "ha", "dh", "ei", "aj", "ge", "fb", "af", "ag", "aa", "fd", "jc", "cf", "ed", "ca", "be", "fi", "jh", "fa", "he", "ha", "bi", "jh", "ec", "gh", "bj", "jf", "bb", "if", "ga", "cd", "if", "id", "gg", "cc", "fh", "ce", "be", "cd", "eh", "cg", "ie", "fc", "gf", "eg", "aa", "bb", "ha", "ii", "di", "jj", "cj", "bh", "de", "fh", "bf", "ec", "ie", "jg", "cj", "hg", "jj", "cj", "ee", "jf", "eb", "gi", "dg", "ii", "ed", "hg", "ji", "af", "gf", "fb", "de", "bc", "cc", "fe", "aa", "ba", "gi", "ed", "gg", "cc", "ii", "bg", "ej", "fj", "bj", "eh", "bh", "be", "af", "fb", "db", "ca", "jc", "df", "cg", "gc", "ij", "fi", "cj", "ii", "ch", "da", "gh", "ia", "fd", "eg", "hj", "ga", "ab", "ge", "dg", "fi", "fj", "bh", "hh", "ig", "db", "ba", "db", "dj", "jf", "bf", "aa", "ad", "ch", "ie", "hi", "ca", "ba", "ed", "bf", "if", "ga", "hc", "fh", "ic", "hc", "fi", "dd", "bi", "hd", "ai", "ee", "be", "fa", "cb", "fd", "fc", "hi", "hi", "dj", "ai", "ba", "fb", "ia", "hh", "bj", "dj", "dh", "ha", "ad", "if", "ih", "bc", "cg", "fd", "eh", "be", "be", "gd", "jc", "di", "bh", "dh", "ha", "je", "bf", "jg", "ea", "bc", "cg", "dj", "hb", "ce", "fj", "ei", "fe", "cg", "jj", "ed", "he", "ja", "ia", "hj", "fg", "ag", "gf", "gg", "hf", "fc", "cb", "dh", "id", "hi", "ec", "cg", "jg", "bj", "gi", "je", "eh", "ag", "cd", "ei", "dg", "da", "hb", "dj", "hj", "ij", "fg", "ch", "ib", "ea", "db", "aj", "di", "ih", "bh", "ea", "bh", "ij", "bi", "hg", "ii", "eb", "ge", "ef", "de", "aa", "eb", "jg", "ib", "cd", "ah", "hj", "ff", "fb", "hj", "gb", "di", "ji", "fe", "dg", "cd", "fd", "eb", "gb", "ec"}, 'd', 44},
		{[]string{"ab", "bb"}, 'b', 1},
		{[]string{"bc", "bb", "ac", "cc", "bb"}, 'c', 1},
	} {
		if got := score(tc.cards, tc.x); got != tc.want {
			t.Fatalf("score(%v, %q) = %v, want %v", tc.cards, tc.x, got, tc.want)
		}

		if got := score2(tc.cards, tc.x); got != tc.want {
			t.Fatalf("score(%v, %q) = %v, want %v", tc.cards, tc.x, got, tc.want)
		}
	}
}
