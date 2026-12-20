// Package ipo is LeetCode problem 502, IPO.
//
// Maximize the final capital by finishing at most k projects, each needing a minimum capital to start.
//
// https://leetcode.com/problems/ipo/
//
// Suppose LeetCode will start its IPO soon. In order to sell a good price of its shares to Venture Capital, LeetCode would like to work on some projects to increase its capital before the IPO. Since it has limited resources, it can only finish at most k distinct projects before the IPO. Help LeetCode design the best way to maximize its total capital after finishing at most k distinct projects.
//
// You are given n projects where the i^th project has a pure profit profits[i] and a minimum capital of capital[i] is needed to start it.
//
// Initially, you have w capital. When you finish a project, you will obtain its pure profit and the profit will be added to your total capital.
//
// Pick a list of at most k distinct projects from given projects to maximize your final capital, and return the final maximized capital.
//
// The answer is guaranteed to fit in a 32-bit signed integer.
//
// Constraints:
//
// - 1 <= k <= 10^5
// - 0 <= w <= 10^9
// - n == profits.length
// - n == capital.length
// - 1 <= n <= 10^5
// - 0 <= profits[i] <= 10^4
// - 0 <= capital[i] <= 10^9
package ipo

import (
	"container/heap"
	"slices"
)

// Project is a project's profit and the capital it needs.
type Project struct {
	Profit  int
	Capital int
}

// An IntMaxHeap is a max-heap of integers.
type IntMaxHeap []int

// Len implements heap.Interface.
func (h IntMaxHeap) Len() int { return len(h) }

// Less implements heap.Interface.
func (h IntMaxHeap) Less(i, j int) bool { return h[i] > h[j] }

// Swap implements heap.Interface.
func (h IntMaxHeap) Swap(i, j int) { h[i], h[j] = h[j], h[i] }

// Push implements heap.Interface.
func (h *IntMaxHeap) Push(x any) {
	// Push and Pop use pointer receivers because they modify the slice's length,
	// not just its contents.
	*h = append(*h, x.(int))
}

// Pop implements heap.Interface.
func (h *IntMaxHeap) Pop() any {
	old := *h
	n := len(old)
	x := old[n-1]
	*h = old[0 : n-1]

	return x
}

func findMaximizedCapital(k, w int, profits, capital []int) int {
	// Approach: Sort projects by capital, push affordable profits into a max-heap, and take the largest profit k times.
	n := len(profits)

	projects := make([]Project, n)
	for i := range n {
		projects[i] = Project{Profit: profits[i], Capital: capital[i]}
	}

	// Sort projects by capital in ascending order.
	// This allows us to efficiently find projects that can be started with the current capital `w`.
	slices.SortFunc(projects, func(a, b Project) int { return a.Capital - b.Capital })

	i := 0
	h := &IntMaxHeap{}
	for ; 0 < k; k-- {
		// Push all projects that can be started with the current capital `w`.
		for ; i < len(projects) && projects[i].Capital <= w; i++ {
			heap.Push(h, projects[i].Profit)
		}

		// If there are no projects that can be started, return the current capital `w`.
		if h.Len() == 0 {
			return w
		}

		// Pop the project with the maximum profit from the heap.
		w += heap.Pop(h).(int)
	}

	return w
}
