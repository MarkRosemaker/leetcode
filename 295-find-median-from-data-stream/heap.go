package findmedianfromdatastream

import (
	"cmp"
	"container/heap"
)

var (
	_ heap.Interface = (*Min[int])(nil)
	_ heap.Interface = (*Max[int])(nil)
)

type (
	// Min is a min-heap of ordered values.
	Min[C cmp.Ordered] []C
	// Max is a max-heap of ordered values.
	Max[C cmp.Ordered] []C
)

// Len implements heap.Interface.
func (h Min[_]) Len() int { return len(h) }

// Len implements heap.Interface.
func (h Max[_]) Len() int { return len(h) }

// Less implements heap.Interface.
func (h Min[_]) Less(i, j int) bool { return h[i] < h[j] }

// Less implements heap.Interface.
func (h Max[_]) Less(i, j int) bool { return h[i] > h[j] }

// Swap implements heap.Interface.
func (h Min[_]) Swap(i, j int) { h[i], h[j] = h[j], h[i] }

// Swap implements heap.Interface.
func (h Max[_]) Swap(i, j int) { h[i], h[j] = h[j], h[i] }

// Push implements the problem's push.
func (h *Min[C]) Push(x any) {
	// Push and Pop use pointer receivers because they modify the slice's length,
	// not just its contents.
	*h = append(*h, x.(C))
}

// Push implements the problem's push.
func (h *Max[C]) Push(x any) {
	// Push and Pop use pointer receivers because they modify the slice's length,
	// not just its contents.
	*h = append(*h, x.(C))
}

// Pop implements heap.Interface.
func (h *Min[_]) Pop() any {
	old := *h
	n := len(old)
	x := old[n-1]
	*h = old[0 : n-1]

	return x
}

// Pop implements heap.Interface.
func (h *Max[_]) Pop() any {
	old := *h
	n := len(old)
	x := old[n-1]
	*h = old[0 : n-1]

	return x
}
