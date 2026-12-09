package maximumvalueofconcatenatedbinarysegments

import (
	"testing"
)

func TestMaxValue(t *testing.T) {
	t.Parallel()

	for _, tc := range []struct {
		nums1 []int
		nums0 []int
		want  int
	}{
		// At index 0, nums1[0] = 1 and nums0[0] = 1, so the segment formed is "10".
		// At index 1, nums1[1] = 2 and nums0[1] = 0, so the segment formed is "11".
		// Reordering the segments as "11" followed by "10" produces the binary string "1110".
		// The binary number "1110" has value 14 which is the maximum possible value.
		{[]int{1, 2}, []int{1, 0}, 0b1110},
		// At index 0, nums1[0] = 3 and nums0[0] = 0, so the segment formed is "111".
		// At index 1, nums1[1] = 1 and nums0[1] = 3, so the segment formed is "1000".
		// Reordering the segments as "111" followed by "1000" produces the binary string "1111000".
		// The binary number "1111000" has value 120 which is the maximum possible value.
		{[]int{3, 1}, []int{0, 3}, 0b1111000},
		{[]int{2288, 4019}, []int{281, 10000}, 307043257},
		{[]int{3, 3}, []int{2, 1}, 0b111011100},
		{[]int{2, 3}, []int{0, 4}, 0b111110000},
		{[]int{1, 1038, 1, 3725, 6296, 2962, 4, 2930, 7976, 5, 1, 8612, 1363, 4011, 251, 1321, 831, 7334, 16, 114, 3784, 9467, 814, 88, 4318, 3230}, []int{0, 10000, 0, 10000, 6707, 10000, 1, 10000, 9765, 126, 16, 7051, 2746, 9435, 8604, 5148, 1054, 913, 1, 2810, 2756, 800, 5236, 7699, 9286, 9353}, 347249466},
	} {
		if got := maxValue(tc.nums1, tc.nums0); got != tc.want {
			t.Fatalf("maxValue(%#v, %#v) = %b, want %b", tc.nums1, tc.nums0, got, tc.want)
		}
	}
}
