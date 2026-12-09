// Package tree holds a binary search tree and its three traversals.
package tree

// BinaryNode is a node of a binary search tree.
type BinaryNode struct {
	Data  int
	Left  *BinaryNode
	Right *BinaryNode
}

// NewBinaryNode returns a tree of one node holding value.
func NewBinaryNode(value int) *BinaryNode {
	return &BinaryNode{Data: value}
}

// Insert adds value to the tree, to the left of the values greater than it.
func (n *BinaryNode) Insert(value int) {
	if value <= n.Data {
		if n.Left == nil {
			n.Left = NewBinaryNode(value)
		} else {
			n.Left.Insert(value)
		}
	} else {
		if n.Right == nil {
			n.Right = NewBinaryNode(value)
		} else {
			n.Right.Insert(value)
		}
	}
}

// Contains reports whether the tree holds value.
func (n *BinaryNode) Contains(value int) bool {
	if n.Data == value {
		return true
	}

	if value < n.Data {
		if n.Left == nil {
			return false
		}

		return n.Left.Contains(value)
	} else {
		if n.Right == nil {
			return false
		}

		return n.Right.Contains(value)
	}
}

func (n *BinaryNode) inOrder(visit func(int)) {
	if n.Left != nil {
		n.Left.inOrder(visit)
	}

	visit(n.Data)

	if n.Right != nil {
		n.Right.inOrder(visit)
	}
}

func (n *BinaryNode) preOrder(visit func(int)) {
	visit(n.Data)

	if n.Left != nil {
		n.Left.preOrder(visit)
	}

	if n.Right != nil {
		n.Right.preOrder(visit)
	}
}

func (n *BinaryNode) postOrder(visit func(int)) {
	if n.Left != nil {
		n.Left.postOrder(visit)
	}

	if n.Right != nil {
		n.Right.postOrder(visit)
	}

	visit(n.Data)
}
