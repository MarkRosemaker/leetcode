package validatebinarytreenodes

import "testing"

func TestValidateBinaryTreeNodes(t *testing.T) {
	t.Parallel()

	for _, tc := range []struct {
		n          int
		leftChild  []int
		rightChild []int
		want       bool
	}{
		{4, []int{1, -1, 3, -1}, []int{2, -1, -1, -1}, true},
		{4, []int{1, -1, 3, -1}, []int{2, 3, -1, -1}, false},
		{2, []int{1, 0}, []int{-1, -1}, false},
		{6, []int{1, -1, -1, 4, -1, -1}, []int{2, -1, -1, 5, -1, -1}, false},

		{5, []int{2, 2, -1, 1, 3}, []int{2, 2, 1, 2, 1}, false},
		{4, []int{3, -1, 1, -1}, []int{-1, -1, 0, -1}, true},
	} {
		if got := validateBinaryTreeNodes(tc.n, tc.leftChild, tc.rightChild); got != tc.want {
			t.Fatalf("validateBinaryTreeNodes(%v, %v, %v) = %v, want %v", tc.n, tc.leftChild, tc.rightChild, got, tc.want)
		}
	}
}
