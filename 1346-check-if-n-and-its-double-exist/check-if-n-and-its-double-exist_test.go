package checkifnanditsdoubleexist

import "testing"

func TestCheckIfExist(t *testing.T) {
	t.Parallel()

	for _, tc := range []struct {
		arr  []int
		want bool
	}{
		// N` = 10` is the double of M` = 5`,that is, `10 = 2 * 5`.
		{[]int{10, 2, 5, 3}, true},
		// N` = 14` is the double of M` = 7`,that is, `14 = 2 * 7`.
		{[]int{7, 1, 14, 11}, true},
		// In this case does not exist N and M, such that N = 2 * M.
		{[]int{3, 1, 7, 11}, false},
	} {
		if got := checkIfExist(tc.arr); got != tc.want {
			t.Fatalf("checkIfExist(%v) = %v, want %v", tc.arr, got, tc.want)
		}
	}
}
