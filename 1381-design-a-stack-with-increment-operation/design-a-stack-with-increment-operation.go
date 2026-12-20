// Package designastackwithincrementoperation is LeetCode problem 1381, Design a Stack With Increment Operation.
//
// Design a stack with a maximum size that can increment its bottom k elements.
//
// https://leetcode.com/problems/design-a-stack-with-increment-operation/
//
// Design a stack that supports increment operations on its elements.
//
// Implement the CustomStack class:
//
// - CustomStack(int maxSize) Initializes the object with maxSize which is the maximum number of elements in the stack.
// - void push(int x) Adds x to the top of the stack if the stack has not reached the maxSize.
// - int pop() Pops and returns the top of the stack or -1 if the stack is empty.
// - void inc(int k, int val) Increments the bottom k elements of the stack by val. If there are less than k elements in the stack, increment all the elements in the stack.
//
// Constraints:
//
// - 1 <= maxSize, x, k <= 1000
// - 0 <= val <= 100
// - At most 1000 calls will be made to each method of increment, push and pop each separately.
package designastackwithincrementoperation

// CustomStack is the design the problem asks for.
type CustomStack struct {
	// Approach: Use a capped slice as the stack and increment the bottom k elements directly with a loop.
	stack   []int
	maxSize int
}

// Constructor initializes the object with `maxSize` which is the maximum number of elements in the stack.
func Constructor(maxSize int) CustomStack {
	return CustomStack{maxSize: maxSize}
}

// Push adds `x` to the top of the stack if the stack hasn't reached the `maxSize`.
func (c *CustomStack) Push(x int) {
	if len(c.stack) < c.maxSize {
		c.stack = append(c.stack, x)
	}
}

// Pop pops and returns the top of stack or -1 if the stack is empty.
func (c *CustomStack) Pop() int {
	// If the stack is empty, return -1.
	if len(c.stack) == 0 {
		return -1
	}

	// Pop the last element from the stack and return it.
	defer func() { c.stack = c.stack[:len(c.stack)-1] }()

	return c.stack[len(c.stack)-1]
}

// Increment increments the bottom `k` elements of the stack by `val`. If there are less than `k` elements in the stack, just increment all the elements in the stack.
func (c *CustomStack) Increment(k, val int) {
	k = min(len(c.stack), k)

	for i := range k {
		c.stack[i] += val
	}
}
