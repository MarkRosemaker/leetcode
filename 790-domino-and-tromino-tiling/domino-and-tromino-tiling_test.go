package dominoandtrominotiling

import "testing"

func TestNumTilings(t *testing.T) {
	t.Parallel()

	for _, tc := range []struct {
		n    int
		want int
	}{
		// The five different ways are show above.
		{3, 5},
		{1, 1},

		{2, 2},
		{4, 11},
		{5, 24},
		{6, 53},
		{7, 117},
		{30, 312342182},
		{50, 451995198},
		{1000, 979232805},
		// {1e10, 900502756},
	} {
		if got := numTilings(tc.n); got != tc.want {
			t.Fatalf("numTilings(%v) = %v, want %v", tc.n, got, tc.want)
		}

		if got := numTilings2(tc.n); got != tc.want {
			t.Fatalf("numTilings2(%v) = %v, want %v", tc.n, got, tc.want)
		}

		if got := numTilings3(tc.n); got != tc.want {
			t.Fatalf("numTilings3(%v) = %v, want %v", tc.n, got, tc.want)
		}
	}
}
