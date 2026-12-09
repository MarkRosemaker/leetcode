package findthesmallestdivisorgivenathreshold

import "testing"

func TestSmallestDivisor(t *testing.T) {
	t.Parallel()

	for _, tc := range []struct {
		nums      []int
		threshold int
		want      int
	}{
		// We can get a sum to 17 (1+2+5+9) if the divisor is 1.
		// If the divisor is 4 we can get a sum of 7 (1+1+2+3) and if the divisor is 5 the sum will be 5 (1+1+1+2).
		{[]int{1, 2, 5, 9}, 6, 5},
		{[]int{44, 22, 33, 11, 1}, 5, 44},
		{[]int{21212, 10101, 12121}, 1000000, 1},
		{[]int{2, 3, 5, 7, 11}, 11, 3},
	} {
		if got := smallestDivisor(tc.nums, tc.threshold); got != tc.want {
			t.Fatalf("smallestDivisor(%v, %v) = %v, want %v", tc.nums, tc.threshold, got, tc.want)
		}
	}
}
