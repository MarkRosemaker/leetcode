package coinchange

import "testing"

func TestMakeChange(t *testing.T) {
	t.Parallel()

	for _, tc := range []struct {
		coins []int
		money int
		want  int
	}{
		{[]int{25, 10, 5, 1}, 0, 1},
		{[]int{25, 10, 5, 1}, 10, 4},
		{[]int{25, 10, 5, 1}, 100, 242},
		{[]int{2}, 3, 0},
	} {
		if got := makeChange(tc.coins, tc.money); got != tc.want {
			t.Errorf("makeChange(%v, %d) = %d, want %d", tc.coins, tc.money, got, tc.want)
		}
	}
}
