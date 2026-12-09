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
	// A min-heap of ordered values.
	Min[C cmp.Ordered] []C
	// A max-heap of ordered values.
	Max[C cmp.Ordered] []C
)

func (h Min[_]) Len() int           { return len(h) }
func (h Max[_]) Len() int           { return len(h) }
func (h Min[_]) Less(i, j int) bool { return h[i] < h[j] }
func (h Max[_]) Less(i, j int) bool { return h[i] > h[j] }
func (h Min[_]) Swap(i, j int)      { h[i], h[j] = h[j], h[i] }
func (h Max[_]) Swap(i, j int)      { h[i], h[j] = h[j], h[i] }

func (h *Min[C]) Push(x any) {
	// Push and Pop use pointer receivers because they modify the slice's length,
	// not just its contents.
	*h = append(*h, x.(C))
}

func (h *Max[C]) Push(x any) {
	// Push and Pop use pointer receivers because they modify the slice's length,
	// not just its contents.
	*h = append(*h, x.(C))
}

func (h *Min[_]) Pop() any {
	old := *h
	n := len(old)
	x := old[n-1]
	*h = old[0 : n-1]

	return x
}

func (h *Max[_]) Pop() any {
	old := *h
	n := len(old)
	x := old[n-1]
	*h = old[0 : n-1]

	return x
}
