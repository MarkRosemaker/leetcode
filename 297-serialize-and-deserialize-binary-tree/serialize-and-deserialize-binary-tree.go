// Package serializeanddeserializebinarytree is LeetCode problem 297, Serialize and Deserialize Binary Tree.
//
// Codec serializes a binary tree to a string and deserializes it back.
//
// https://leetcode.com/problems/serialize-and-deserialize-binary-tree/
//
// Serialization is the process of converting a data structure or object into a sequence of bits so that it can be stored in a file or memory buffer, or transmitted across a network connection link to be reconstructed later in the same or another computer environment.
//
// Design an algorithm to serialize and deserialize a binary tree. There is no restriction on how your serialization/deserialization algorithm should work. You just need to ensure that a binary tree can be serialized to a string and this string can be deserialized to the original tree structure.
//
// Clarification: The input/output format is the same as how LeetCode serializes a binary tree (https://support.leetcode.com/hc/en-us/articles/32442719377939-How-to-create-test-cases-on-LeetCode#h_01J5EGREAW3NAEJ14XC07GRW1A). You do not necessarily need to follow this format, so please be creative and come up with different approaches yourself.
//
// Constraints:
//
// - The number of nodes in the tree is in the range [0, 10^4].
// - -1000 <= Node.val <= 1000
package serializeanddeserializebinarytree

import (
	"bytes"
	"strconv"

	"github.com/MarkRosemaker/leetcode-ds/binarytree"
)

// TreeNode is a node of a binary tree, as LeetCode defines it.
type TreeNode = binarytree.Node[int]

const (
	base        = 36
	preLeft     = '<'
	sepBranches = ','
	postRight   = '>'
	notANumber  = string(preLeft) + string(sepBranches) + string(postRight)
)

// Codec is the design the problem asks for.
type Codec struct {
	// Approach: Serialize by preorder traversal, append values and structure markers. Deserialize by reconstructing tree from encoded string.
	data []byte
}

// Constructor returns a new Codec.
func Constructor() Codec { return Codec{} }

// Serializes a tree to a single string.
func (c *Codec) serialize(root *TreeNode) string {
	c.serializeAppend(root)
	return string(c.data)
}

func (c *Codec) serializeAppend(root *TreeNode) {
	if root == nil {
		return
	}

	c.data = encodeNum(c.data, root.Val)

	if root.Left == nil && root.Right == nil {
		return
	}

	c.data = append(c.data, preLeft)
	c.serializeAppend(root.Left)
	c.data = append(c.data, ',')
	c.serializeAppend(root.Right)
	c.data = append(c.data, postRight)
}

// Deserializes your encoded data to tree.
func (c *Codec) deserialize(data string) *TreeNode {
	c.data = []byte(data)
	n, _ := c.deserializeFrom(0)
	return n
}

func (c *Codec) deserializeFrom(i int) (*TreeNode, int) {
	if i > len(c.data)-1 {
		return nil, len(c.data)
	}

	switch c.data[i] {
	case sepBranches, postRight:
		return nil, i + 1 // right or left node is nil
	}

	start := i

	idxNaN := bytes.IndexAny(c.data[i:], notANumber)
	if idxNaN == -1 {
		return &TreeNode{Val: decodeNum(c.data[start:])}, len(c.data)
	}

	i += idxNaN

	n := &TreeNode{Val: decodeNum(c.data[start:i])}

	if c.data[i] != preLeft {
		return n, i + 1
	}

	n.Left, i = c.deserializeFrom(i + 1)

	if c.data[i-1] == sepBranches {
		n.Right, i = c.deserializeFrom(i)
	}

	return n, i + 1
}

func encodeNum(buf []byte, num int) []byte { return strconv.AppendInt(buf, int64(num), base) }
func decodeNum(b []byte) int {
	i, _ := strconv.ParseInt(string(b), base, 0)
	return int(i)
}
