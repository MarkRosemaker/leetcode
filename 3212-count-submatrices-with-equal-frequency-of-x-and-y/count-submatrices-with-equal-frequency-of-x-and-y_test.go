package countsubmatriceswithequalfrequencyofxandy

import (
	"testing"
)

func TestNumberOfSubmatrices(t *testing.T) {
	t.Parallel()

	for _, tc := range []struct {
		grid [][]byte
		want int
	}{
		{
			[][]byte{
				{'X', 'Y', '.'},
				{'Y', '.', '.'},
			},
			3,
		},
		// No submatrix has an equal frequency of 'X' and 'Y'.
		{
			[][]byte{
				{'X', 'X'},
				{'X', 'Y'},
			},
			0,
		},
		// No submatrix has at least one 'X'.
		{
			[][]byte{
				{'.', '.'},
				{'.', '.'},
			},
			0,
		},
	} {
		if got := numberOfSubmatrices(tc.grid); got != tc.want {
			t.Fatalf("numberOfSubmatrices(%v) = %v, want %v", tc.grid, got, tc.want)
		}
	}
}
