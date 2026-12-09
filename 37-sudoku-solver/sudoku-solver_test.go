package sudokusolver

import (
	"slices"
	"testing"
)

func TestSolveSudoku(t *testing.T) {
	t.Parallel()

	for _, tc := range []struct {
		board [][]byte
		want  [][]byte
	}{
		// The input board is shown above and the only valid solution is shown below:
		{[][]byte{
			[]byte("53..7...."),
			[]byte("6..195..."),
			[]byte(".98....6."),
			[]byte("8...6...3"),
			[]byte("4..8.3..1"),
			[]byte("7...2...6"),
			[]byte(".6....28."),
			[]byte("...419..5"),
			[]byte("....8..79"),
		}, [][]byte{
			[]byte("534678912"),
			[]byte("672195348"),
			[]byte("198342567"),
			[]byte("859761423"),
			[]byte("426853791"),
			[]byte("713924856"),
			[]byte("961537284"),
			[]byte("287419635"),
			[]byte("345286179"),
		}},
		{[][]byte{
			[]byte("..9748..."),
			[]byte("7........"),
			[]byte(".2.1.9..."),
			[]byte("..7...24."),
			[]byte(".64.1.59."),
			[]byte(".98...3.."),
			[]byte("...8.3.2."),
			[]byte("........6"),
			[]byte("...2759.."),
		}, [][]byte{
			[]byte("519748632"),
			[]byte("783652419"),
			[]byte("426139875"),
			[]byte("357986241"),
			[]byte("264317598"),
			[]byte("198524367"),
			[]byte("975863124"),
			[]byte("832491756"),
			[]byte("641275983"),
		}},
	} {
		got := make([][]byte, len(tc.board))
		for i, row := range tc.board {
			got[i] = slices.Clone(row)
		}

		if solveSudoku(got); !slices.EqualFunc(got, tc.want, slices.Equal) {
			t.Fatalf("solveSudoku(%q) -> %q, want %q", tc.board, got, tc.want)
		}
	}
}
