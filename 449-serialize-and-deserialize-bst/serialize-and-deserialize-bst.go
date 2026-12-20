// Package serializeanddeserializebst is LeetCode problem 449, Serialize and Deserialize BST.
//
// Design an algorithm to serialize a binary search tree to a compact string and deserialize it back.
//
// https://leetcode.com/problems/serialize-and-deserialize-bst/
//
// Serialization is converting a data structure or object into a sequence of bits so that it can be stored in a file or memory buffer, or transmitted across a network connection link to be reconstructed later in the same or another computer environment.
//
// Design an algorithm to serialize and deserialize a binary search tree. There is no restriction on how your serialization/deserialization algorithm should work. You need to ensure that a binary search tree can be serialized to a string, and this string can be deserialized to the original tree structure.
//
// The encoded string should be as compact as possible.
//
// Constraints:
//
// - The number of nodes in the tree is in the range [0, 10^4].
// - 0 <= Node.val <= 10^4
// - The input tree is guaranteed to be a binary search tree.
package serializeanddeserializebst

import (
	"strconv"

	"github.com/MarkRosemaker/leetcode-ds/binarytree"
)

// TreeNode is a node of a binary tree, as LeetCode defines it.
type TreeNode = binarytree.Node[int]

const (
	sepLeftStart = '('
	sepLeftEnd   = ','
	sepRightEnd  = ')'
)

// Codec is the design the problem asks for.
type Codec struct {
	// Approach: Serialize preorder as value(left,right) with parentheses and commas, and parse it back recursively with a shared cursor.
	data []byte
	i    int
}

// Constructor returns a new Codec.
func Constructor() Codec { return Codec{} }

func (c *Codec) serialize(root *TreeNode) string {
	c.serializeWrite(root)
	return string(c.data)
}

func (c *Codec) serializeWrite(root *TreeNode) {
	if root == nil {
		return
	}

	c.data = append(c.data, []byte(strconv.Itoa(root.Val))...)

	if root.Left == nil && root.Right == nil {
		return
	}

	c.data = append(c.data, sepLeftStart)
	c.serializeWrite(root.Left)
	c.data = append(c.data, sepLeftEnd)
	c.serializeWrite(root.Right)
	c.data = append(c.data, sepRightEnd)
}

func (c *Codec) deserialize(data string) *TreeNode {
	c.data = []byte(data)
	return c.deserializeRead()
}

func (c *Codec) deserializeRead() *TreeNode {
	var n *TreeNode

	for {
		if c.i == len(c.data) {
			return n
		}

		b := c.data[c.i]
		c.i++

		switch b {
		case sepLeftStart:
			n.Left = c.deserializeRead()
			n.Right = c.deserializeRead()
		case sepLeftEnd, sepRightEnd:
			return n
		default:
			if n == nil {
				n = &TreeNode{}
			}

			n.Val = n.Val*10 + int(b-'0')
		}
	}
}
