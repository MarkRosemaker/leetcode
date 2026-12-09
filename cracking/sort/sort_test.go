package sort

import (
	"fmt"
	"slices"
	"testing"
)

func TestSort(t *testing.T) {
	testCases := [][]int{
		{},
		{1},
		{5, 2, 9, 1, 5, 6},
		{3, 0, 2, 5, -1, 4, 1},
		{10, 7, 8, 9, 1, 5},
	}

	for _, algo := range []struct {
		name string
		fn   func([]int)
	}{
		{"Bubble", bubble},
		{"Merge", mergeSort},
		{"Quick", quickSort},
	} {
		t.Run(algo.name, func(t *testing.T) {
			for i, tc := range testCases {
				t.Run(fmt.Sprintf("%d", i), func(t *testing.T) {
					arr := slices.Clone(tc)
					algo.fn(arr)

					if !slices.IsSorted(arr) {
						t.Errorf("Expected sorted array but got %v", arr)
					}
				})

				t.Run(fmt.Sprintf("%d-reverse", i), func(t *testing.T) {
					arr := slices.Clone(tc)
					slices.Reverse(arr)

					algo.fn(arr)

					if !slices.IsSorted(arr) {
						t.Errorf("Expected sorted array but got %v", arr)
					}
				})
			}
		})
	}
}
