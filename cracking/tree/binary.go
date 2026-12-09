package tree

import "fmt"

type BinaryNode struct {
	Data  int
	Left  *BinaryNode
	Right *BinaryNode
}

func NewBinaryNode(value int) *BinaryNode {
	return &BinaryNode{Data: value}
}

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

func (n *BinaryNode) printInOrder() {
	if n.Left != nil {
		n.Left.printInOrder()
	}

	fmt.Println(n.Data)

	if n.Right != nil {
		n.Right.printInOrder()
	}
}

func (n *BinaryNode) printPreOrder() {
	fmt.Println(n.Data)

	if n.Left != nil {
		n.Left.printPreOrder()
	}

	if n.Right != nil {
		n.Right.printPreOrder()
	}
}

func (n *BinaryNode) printPostOrder() {
	if n.Left != nil {
		n.Left.printPostOrder()
	}

	if n.Right != nil {
		n.Right.printPostOrder()
	}

	fmt.Println(n.Data)
}
