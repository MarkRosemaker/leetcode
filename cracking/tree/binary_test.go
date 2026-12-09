package tree

import (
	"slices"
	"testing"
)

func TestBinaryNode(t *testing.T) {
	t.Parallel()

	root := NewBinaryNode(5)
	for _, v := range []int{3, 8, 1, 4, 9} {
		root.Insert(v)
	}

	for _, v := range []int{5, 3, 8, 1, 4, 9} {
		if !root.Contains(v) {
			t.Errorf("Contains(%d) = false", v)
		}
	}

	if root.Contains(7) {
		t.Error("Contains(7) = true")
	}

	for _, tc := range []struct {
		name string
		walk func(*BinaryNode, func(int))
		want []int
	}{
		{"in order", (*BinaryNode).inOrder, []int{1, 3, 4, 5, 8, 9}},
		{"pre-order", (*BinaryNode).preOrder, []int{5, 3, 1, 4, 8, 9}},
		{"post-order", (*BinaryNode).postOrder, []int{1, 4, 3, 9, 8, 5}},
	} {
		var got []int

		tc.walk(root, func(v int) { got = append(got, v) })

		if !slices.Equal(got, tc.want) {
			t.Errorf("%s = %v, want %v", tc.name, got, tc.want)
		}
	}
}
