package wordsearch

import "testing"

func TestExist(t *testing.T) {
	t.Parallel()

	for _, tc := range []struct {
		board [][]byte
		word  string
		want  bool
	}{
		{[][]byte{
			[]byte("ABCE"),
			[]byte("SFCS"),
			[]byte("ADEE"),
		}, "ABCCED", true},
		{[][]byte{
			[]byte("ABCE"),
			[]byte("SFCS"),
			[]byte("ADEE"),
		}, "SEE", true},
		{[][]byte{
			[]byte("ABCE"),
			[]byte("SFCS"),
			[]byte("ADEE"),
		}, "ABCB", false},
		{[][]byte{
			[]byte("a"),
		}, "a", true},
		{[][]byte{
			[]byte("ABCE"),
			[]byte("SFES"),
			[]byte("ADEE"),
		}, "ABCESEEEFS", true},
		{[][]byte{
			[]byte("CAA"),
			[]byte("AAA"),
			[]byte("BCD"),
		}, "AAB", true},
		{[][]byte{
			[]byte("ab"),
			[]byte("cd"),
		}, "abcd", false},
	} {
		if got := exist(tc.board, tc.word); got != tc.want {
			t.Fatalf("exist(%q, %q) = %v, want %v", tc.board, tc.word, got, tc.want)
		}
	}
}
