package complementofbase10integer

import "testing"

func TestBitwiseComplement(t *testing.T) {
	t.Parallel()

	for _, tc := range []struct {
		n    int
		want int
	}{
		// 5 is "101" in binary, with complement "010" in binary, which is 2 in base-10.
		{5, 2},
		// 7 is "111" in binary, with complement "000" in binary, which is 0 in base-10.
		{7, 0},
		// 10 is "1010" in binary, with complement "0101" in binary, which is 5 in base-10.
		{10, 5},

		{0, 1},
		{1, 0},
	} {
		if got := bitwiseComplement(tc.n); got != tc.want {
			t.Fatalf("bitwiseComplement(%v) = %v, want %v", tc.n, got, tc.want)
		}
	}
}
