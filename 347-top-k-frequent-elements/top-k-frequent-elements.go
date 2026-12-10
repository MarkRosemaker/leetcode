// Package topkfrequentelements is LeetCode problem 347, Top K Frequent Elements.
//
// Return the k most frequent elements in the array.
//
// https://leetcode.com/problems/top-k-frequent-elements/
//
// Given an integer array nums and an integer k, return the k most frequent elements. You may return the answer in any order.
//
// Constraints:
//
// - 1 <= nums.length <= 10^5
// - -10^4 <= nums[i] <= 10^4
// - k is in the range [1, the number of unique elements in the array].
// - It is guaranteed that the answer is unique.
//
// Follow up: Your algorithm's time complexity must be better than O(n log n), where n is the array's size.
package topkfrequentelements

import (
	"container/heap"
	"slices"
)

func topKFrequent(nums []int, k int) []int {
	// Approach: Use a priority queue (min-heap) to keep track of the k most frequent elements.
	if k == len(nums) {
		return nums // per constraints k must be the number of unique elements
	}

	// count how often each integer appears
	// O(N) time
	count := map[int]int{}
	for _, num := range nums {
		count[num]++
	}

	// initialize a priority queue
	pq := make(PriorityQueue, 0, k+1)
	heap.Init(&pq)

	// Keep k top frequent elements in the heap
	// O(N log k) < O(N log N) time
	for num, cnt := range count {
		heap.Push(&pq, &Item{num: num, count: cnt})

		if pq.Len() > k {
			// discard the most infrequent element
			_ = heap.Pop(&pq)
		}
	}

	// 3. Build an output array
	// O(k) time
	res := make([]int, k)
	for i, it := range pq {
		res[k-i-1] = it.num
	}

	return res
}

// An Item is something we manage in a priority queue.
type Item struct {
	num   int // The value of the item
	count int // The priority of the item in the queue.
	// The index is needed by update and is maintained by the heap.Interface methods.
	index int // The index of the item in the heap.
}

// A PriorityQueue implements heap.Interface and holds Items.
type PriorityQueue []*Item

// Len implements heap.Interface.
func (pq PriorityQueue) Len() int { return len(pq) }

// Less implements heap.Interface.
func (pq PriorityQueue) Less(i, j int) bool {
	// We want Pop to give us the lowest priority so we use less than here.
	return pq[i].count < pq[j].count
}

// Swap implements heap.Interface.
func (pq PriorityQueue) Swap(i, j int) {
	pq[i], pq[j] = pq[j], pq[i]
	pq[i].index = i
	pq[j].index = j
}

// Push implements heap.Interface.
func (pq *PriorityQueue) Push(x any) {
	n := len(*pq)
	item := x.(*Item)
	item.index = n
	*pq = append(*pq, item)
}

// Pop implements heap.Interface.
func (pq *PriorityQueue) Pop() any {
	old := *pq
	n := len(old)
	item := old[n-1]
	old[n-1] = nil  // don't stop the GC from reclaiming the item eventually
	item.index = -1 // for safety
	*pq = old[0 : n-1]

	return item
}

func topKFrequent2(nums []int, k int) []int {
	// count how often each integer appears
	count := map[int]int{}
	for _, num := range nums {
		count[num]++
	}

	// collect all numbers with the same count
	freq := make([][]int, len(nums)+1)
	for num, cnt := range count {
		freq[cnt] = append(freq[cnt], num)
	}

	res := make([]int, k)
	i := 0
	for _, sameCount := range slices.Backward(freq) {
		for _, num := range sameCount {
			res[i] = num
			i++

			if i == k {
				return res // done
			}
		}
	}

	return res[:i] // violates constraints
}
