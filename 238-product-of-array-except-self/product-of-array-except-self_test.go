package productofarrayexceptself

import (
	"slices"
	"testing"
)

func TestProductExceptSelf(t *testing.T) {
	t.Parallel()

	for _, tc := range []struct {
		nums []int
		want []int
	}{
		{[]int{1, 2, 3, 4}, []int{24, 12, 8, 6}},
		{[]int{-1, 1, 0, -3, 3}, []int{0, 0, 9, 0, 0}},
	} {
		if got := productExceptSelf(tc.nums); !slices.Equal(got, tc.want) {
			t.Fatalf("productExceptSelf(%v) = %v, want %v", tc.nums, got, tc.want)
		}
	}
}
