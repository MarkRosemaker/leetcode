package diameterofbinarytree

import (
	"testing"
)

func TestDiameterOfBinaryTree(t *testing.T) {
	t.Parallel()

	for _, tc := range []struct {
		root *TreeNode
		want int
	}{
		// Explanation: 3 is the length of the path [4,2,1,3] or [5,2,1,3].
		{&TreeNode{
			Val: 1,
			Left: &TreeNode{
				Val:   2,
				Left:  &TreeNode{Val: 4},
				Right: &TreeNode{Val: 5},
			},
			Right: &TreeNode{Val: 3},
		}, 3},
		{&TreeNode{
			Val:  1,
			Left: &TreeNode{Val: 2},
		}, 1},
		{&TreeNode{
			Val: 1,
			Left: &TreeNode{
				Val: 2,
				Left: &TreeNode{
					Val: 4,
					Left: &TreeNode{
						Val:   6,
						Right: &TreeNode{Val: 8},
					},
				},
				Right: &TreeNode{
					Val: 5,
					Right: &TreeNode{
						Val:  7,
						Left: &TreeNode{Val: 9},
					},
				},
			},
			Right: &TreeNode{Val: 3},
		}, 6},
	} {
		if got := diameterOfBinaryTree(tc.root); got != tc.want {
			t.Fatalf("diameterOfBinaryTree(%s) = %v, want %v", tc.root, got, tc.want)
		}
	}
}
