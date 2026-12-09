package containvirus

import (
	"slices"
	"testing"
)

func TestContainVirus(t *testing.T) {
	t.Parallel()

	for _, tc := range []struct {
		isInfected [][]int
		want       int
	}{
		// There are 2 contaminated regions.
		// On the first day, add 5 walls to quarantine the viral region on the left. The board after the virus spreads is:
		//
		// On the second day, add 5 walls to quarantine the viral region on the right. The virus is fully contained.
		{[][]int{
			{0, 1, 0, 0, 0, 0, 0, 1},
			{0, 1, 0, 0, 0, 0, 0, 1},
			{0, 0, 0, 0, 0, 0, 0, 1},
			{0, 0, 0, 0, 0, 0, 0, 0},
		}, 10},
		// Even though there is only one cell saved, there are 4 walls built.
		// Notice that walls are only built on the shared boundary of two different cells.
		{[][]int{
			{1, 1, 1},
			{1, 0, 1},
			{1, 1, 1},
		}, 4},
		// The region on the left only builds two new walls.
		{[][]int{
			{1, 1, 1, 0, 0, 0, 0, 0, 0},
			{1, 0, 1, 0, 1, 1, 1, 1, 1},
			{1, 1, 1, 0, 0, 0, 0, 0, 0},
		}, 13},

		{[][]int{
			{0, 1, 0, 0, 0, 0, 0, 1},
			{0, 1, 0, 1, 0, 0, 0, 1},
			{0, 0, 0, 0, 0, 0, 0, 1},
		}, 16},
		{[][]int{
			{0, 1, 1, 1, 1, 0, 1, 1, 0, 0},
			{0, 0, 0, 0, 0, 0, 1, 1, 0, 0},
			{0, 0, 0, 0, 0, 1, 0, 0, 0, 1},
			{0, 0, 1, 0, 0, 0, 0, 1, 0, 0},
			{1, 0, 0, 0, 0, 0, 1, 0, 0, 0},
			{0, 0, 1, 1, 0, 1, 0, 0, 1, 0},
			{0, 0, 0, 0, 0, 0, 0, 0, 0, 1},
			{0, 0, 0, 0, 0, 1, 1, 0, 0, 0},
			{0, 0, 0, 1, 0, 1, 0, 0, 0, 0},
			{0, 0, 1, 0, 0, 0, 0, 0, 1, 0},
		}, 57},
		{[][]int{
			{0, 0, 1, 1, 1, 0, 1, 0, 0, 0},
			{1, 1, 1, 0, 0, 0, 1, 1, 0, 1},
			{0, 0, 0, 0, 0, 0, 1, 0, 0, 0},
			{0, 0, 0, 0, 1, 0, 1, 0, 0, 0},
			{1, 0, 0, 0, 1, 1, 1, 0, 0, 0},
			{0, 0, 0, 1, 0, 1, 1, 0, 0, 0},
			{1, 0, 0, 0, 0, 1, 0, 0, 0, 1},
			{1, 0, 0, 0, 0, 0, 0, 0, 0, 1},
			{0, 1, 0, 0, 0, 0, 0, 0, 1, 0},
			{1, 1, 0, 0, 0, 1, 0, 1, 0, 0},
		}, 59},
		{[][]int{
			{0, 1, 0, 1, 1, 1, 1, 1, 1, 0},
			{0, 0, 0, 1, 0, 0, 0, 0, 0, 0},
			{0, 0, 1, 1, 1, 0, 0, 0, 1, 0},
			{0, 0, 0, 1, 1, 0, 0, 1, 1, 0},
			{0, 1, 0, 0, 1, 0, 1, 1, 0, 1},
			{0, 0, 0, 1, 0, 1, 0, 1, 1, 1},
			{0, 1, 0, 0, 1, 0, 0, 1, 1, 0},
			{0, 1, 0, 1, 0, 0, 0, 1, 1, 0},
			{0, 1, 1, 0, 0, 1, 1, 0, 0, 1},
			{1, 0, 1, 1, 0, 1, 0, 1, 0, 1},
		}, 38},
		{[][]int{
			{0},
		}, 0},
	} {
		isInfected := make([][]int, len(tc.isInfected))
		for i := range tc.isInfected {
			isInfected[i] = slices.Clone(tc.isInfected[i])
		}

		if got := containVirus(isInfected); got != tc.want {
			t.Fatalf("containVirus(%v) = %v, want %v", tc.isInfected, got, tc.want)
		}
	}
}
