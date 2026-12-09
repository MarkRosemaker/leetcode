package countdigitappearances

import (
	"testing"
)

func TestFoo(t *testing.T) {
	t.Parallel()

	for _, tc := range []struct {
		nums  []int
		digit int
		want  int
	}{
		// The digit 2 appears once in 12 and 32, and twice in 22. Thus, the total number of times digit 2 appears is 4.
		{[]int{12, 54, 32, 22}, 2, 4},
		// The digit 9 does not appear in the decimal representation of any element in nums, so the total number of times digit 9 appears is 0.
		{[]int{1, 34, 7}, 9, 0},
		{[]int{10, 101}, 0, 2},
	} {
		if got := countDigitOccurrences(tc.nums, tc.digit); got != tc.want {
			t.Fatalf("countDigitOccurrences(%v, %v) = %v, want %v", tc.nums, tc.digit, got, tc.want)
		}
	}
}
