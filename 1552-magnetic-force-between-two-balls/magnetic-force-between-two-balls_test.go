package magneticforcebetweentwoballs

import (
	"fmt"
	"testing"
)

func TestMaxDistance(t *testing.T) {
	t.Parallel()

	for _, tc := range []struct {
		position []int
		m        int
		want     int
	}{
		// Distributing the 3 balls into baskets 1, 4 and 7 will make the magnetic force between ball pairs [3, 3, 6]. The minimum magnetic force is 3. We cannot achieve a larger minimum magnetic force than 3.
		{[]int{1, 2, 3, 4, 7}, 3, 3},
		// We can use baskets 1 and 1000000000.
		{[]int{5, 4, 3, 2, 1, 1000000000}, 2, 999999999},

		{[]int{1, 2, 3, 4, 5, 6, 7, 8, 9, 10}, 4, 3},
		// {[]int{269826447, 974181916, 225871443, 189215924, 664652743, 592895362, 754562271, 335067223, 996014894, 510353008, 48640772, 228945137}, 3, 3},
	} {
		fmt.Println("--------------------")

		if got := maxDistance(tc.position, tc.m); got != tc.want {
			t.Fatalf("maxDistance(%v, %v) = %v, want %v", tc.position, tc.m, got, tc.want)
		}
	}
}
