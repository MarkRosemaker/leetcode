package containsduplicate

import "testing"

func TestContainsDuplicate(t *testing.T) {
	t.Parallel()

	for _, tc := range []struct {
		nums []int
		want bool
	}{
		{[]int{1, 2, 3, 1}, true},
		{[]int{1, 2, 3, 4}, false},
		{[]int{1, 1, 1, 3, 3, 4, 3, 2, 4, 2}, true},
	} {
		if got := containsDuplicate(tc.nums); got != tc.want {
			t.Fatalf("containsDuplicate(%v) = %v, want %v", tc.nums, got, tc.want)
		}
	}
}
