package validsudoku

import "testing"

func TestIsValidSudoku(t *testing.T) {
	t.Parallel()

	for _, tc := range []struct {
		board [][]byte
		want  bool
	}{
		{[][]byte{[]byte("53..7...."), []byte("6..195..."), []byte(".98....6."), []byte("8...6...3"), []byte("4..8.3..1"), []byte("7...2...6"), []byte(".6....28."), []byte("...419..5"), []byte("....8..79")}, true},
		// Same as Example 1, except with the 5 in the top left corner being modified to 8. Since there are two 8's in the top left 3x3 sub-box, it is invalid.
		{[][]byte{[]byte("83..7...."), []byte("6..195..."), []byte(".98....6."), []byte("8...6...3"), []byte("4..8.3..1"), []byte("7...2...6"), []byte(".6....28."), []byte("...419..5"), []byte("....8..79")}, false},
	} {
		if got := isValidSudoku(tc.board); got != tc.want {
			t.Fatalf("isValidSudoku(%q) = %v, want %v", tc.board, got, tc.want)
		}
	}
}
