package friendsofappropriateages

import "testing"

func TestNumFriendRequests(t *testing.T) {
	t.Parallel()

	for _, tc := range []struct {
		ages []int
		want int
	}{
		// 2 people friend request each other.
		{[]int{16, 16}, 2},
		// Friend requests are made 17 -> 16, 18 -> 17.
		{[]int{16, 17, 18}, 2},
		// Friend requests are made 110 -> 100, 120 -> 110, 120 -> 100.
		{[]int{20, 30, 100, 110, 120}, 3},

		{[]int{108, 115, 5, 24, 82}, 3},
		{[]int{99, 101}, 1},
	} {
		if got := numFriendRequests(tc.ages); got != tc.want {
			t.Fatalf("numFriendRequests(%v) = %v, want %v", tc.ages, got, tc.want)
		}
	}
}
