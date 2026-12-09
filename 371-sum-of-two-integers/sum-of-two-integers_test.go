package sumoftwointegers

import "testing"

func TestGetSum(t *testing.T) {
	t.Parallel()

	for _, tc := range []struct {
		a    int
		b    int
		want int
	}{
		{1, 2, 3},
		{2, 3, 5},
	} {
		if got := getSum(tc.a, tc.b); got != tc.want {
			t.Fatalf("getSum(%v, %v) = %v, want %v", tc.a, tc.b, got, tc.want)
		}
	}
}
