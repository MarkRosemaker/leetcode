// Package findmedianfromdatastream is LeetCode problem 295, Find Median from Data Stream.
//
// MedianFinder finds the median of a data stream.
//
// https://leetcode.com/problems/find-median-from-data-stream/
//
// The median is the middle value in an ordered integer list. If the size of the list is even, there is no middle value, and the median is the mean of the two middle values.
//
// - For example, for arr = [2,3,4], the median is 3.
// - For example, for arr = [2,3], the median is (2 + 3) / 2 = 2.5.
//
// Implement the MedianFinder class:
//
// - MedianFinder() initializes the MedianFinder object.
// - void addNum(int num) adds the integer num from the data stream to the data structure.
// - double findMedian() returns the median of all elements so far. Answers within 10^(-5) of the actual answer will be accepted.
//
// Constraints:
//
// - -10^5 <= num <= 10^5
// - There will be at least one element in the data structure before calling findMedian.
// - At most 5 * 10^4 calls will be made to addNum and findMedian.
//
// Follow up:
//
// - If all integer numbers from the stream are in the range [0, 100], how would you optimize your solution?
// - If 99% of all integer numbers from the stream are in the range [0, 100], how would you optimize your solution?
package findmedianfromdatastream

import (
	"container/heap"
)

// MedianFinder is the design the problem asks for.
type MedianFinder struct {
	// Approach: Use two heaps (max-heap for lower half, min-heap for upper half) to dynamically track and find the median.
	// numbers higher than or equal to the median
	higher Min[int]
	// numbers lower than or equal to the median
	lower Max[int]
}

// Constructor returns a new MedianFinder.
func Constructor() MedianFinder { return MedianFinder{} }

// AddNum implements the problem's addNum.
func (m *MedianFinder) AddNum(num int) {
	if len(m.lower) == 0 || num < m.lower[0] {
		// the number is lower than the median, push it on the heap of lower numbers
		heap.Push(&m.lower, num)

		if len(m.higher) == len(m.lower)-2 {
			heap.Push(&m.higher, heap.Pop(&m.lower)) // balance the heaps
		}

		return
	}

	heap.Push(&m.higher, num)

	if len(m.lower) == len(m.higher)-1 {
		heap.Push(&m.lower, heap.Pop(&m.higher)) // balance the heaps
	}
}

// FindMedian implements the problem's findMedian.
func (m *MedianFinder) FindMedian() float64 {
	if len(m.lower) == len(m.higher) {
		return float64(m.lower[0]+m.higher[0]) / 2
	}

	return float64(m.lower[0])
}
