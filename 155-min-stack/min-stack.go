// Package minstack is LeetCode problem 155, Min Stack.
//
// Design a stack that retrieves its minimum element in constant time.
//
// https://leetcode.com/problems/min-stack/
//
// Design a stack that supports push, pop, top, and retrieving the minimum element in constant time.
//
// Implement the MinStack class:
//
// - MinStack() initializes the stack object.
// - void push(int value) pushes the element value onto the stack.
// - void pop() removes the element on the top of the stack.
// - int top() gets the top element of the stack.
// - int getMin() retrieves the minimum element in the stack.
//
// You must implement a solution with O(1) time complexity for each function.
//
// Constraints:
//
// - -2^31 <= val <= 2^31 - 1
// - Methods pop, top and getMin operations will always be called on non-empty stacks.
// - At most 3 * 10^4 calls will be made to push, pop, top, and getMin.
package minstack

// MinStack is the design the problem asks for.
type MinStack []Item

// An Item holds the value of the item and the current minimum.
type Item [2]int

// Constructor initializes the stack object.
func Constructor() MinStack { return MinStack{} }

// Push pushes the element `val` onto the stack.
func (m *MinStack) Push(val int) {
	if l := len(*m); l == 0 {
		*m = MinStack{{val, val}}
	} else {
		*m = append(*m, Item{val, min((*m)[l-1][1], val)})
	}
}

// Pop removes the element on the top of the stack.
func (m *MinStack) Pop() { *m = (*m)[:len(*m)-1] }

// Top gets the top element of the stack.
func (m MinStack) Top() int { return m[len(m)-1][0] }

// GetMin retrieves the minimum element in the stack.
func (m MinStack) GetMin() int { return m[len(m)-1][1] }
