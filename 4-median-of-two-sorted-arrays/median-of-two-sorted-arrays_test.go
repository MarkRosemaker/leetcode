package medianoftwosortedarrays

import "testing"

func TestFindMedianSortedArrays(t *testing.T) {
	t.Parallel()

	for _, tc := range []struct {
		nums1 []int
		nums2 []int
		want  float64
	}{
		// merged array = [1,2,3] and median is 2.
		{[]int{1, 3}, []int{2}, 2.0},
		// merged array = [1,2,3,4] and median is (2 + 3) / 2 = 2.5.
		{[]int{1, 2}, []int{3, 4}, 2.5},
		{[]int{0, 0}, []int{0, 0}, 0.0},
		{[]int{}, []int{1}, 1.0},
		{[]int{2}, []int{}, 2.0},

		{[]int{1}, []int{}, 1.0},
		{[]int{1, 2, 3}, []int{4}, 2.5},
		{[]int{1, 2, 3, 4}, []int{}, 2.5},
	} {
		if got := findMedianSortedArrays(tc.nums1, tc.nums2); got != tc.want {
			t.Fatalf("findMedianSortedArrays(%v, %v) = %v, want %v", tc.nums1, tc.nums2, got, tc.want)
		}
	}

	const (
		max   = 7
		want1 = 4
		want2 = 4.5
	)

	for i := range max {
		nums1 := make([]int, i)
		for j := range i {
			nums1[j] = j + 1
		}

		nums2 := make([]int, max-i)
		for j := range max - i {
			nums2[j] = j + i + 1
		}

		if got := findMedianSortedArrays(nums1, nums2); got != want1 {
			t.Fatalf("findMedianSortedArrays(%v, %v) = %v, want %v", nums1, nums2, got, want1)
		}

		nums2 = make([]int, max-i+1)
		for j := range max - i + 1 {
			nums2[j] = j + i + 1
		}

		if got := findMedianSortedArrays(nums1, nums2); got != want2 {
			t.Fatalf("findMedianSortedArrays(%v, %v) = %v, want %v", nums1, nums2, got, want2)
		}
	}
}
