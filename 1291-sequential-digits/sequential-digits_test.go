package sequentialdigits

import (
	"fmt"
	"slices"
	"testing"
)

func TestSequentialDigits(t *testing.T) {
	t.Parallel()

	for _, tc := range []struct {
		low  int
		high int
		want []int
	}{
		{100, 300, []int{123, 234}},
		{1000, 13000, []int{1234, 2345, 3456, 4567, 5678, 6789, 12345}},

		{10, 1e9, []int{12, 23, 34, 45, 56, 67, 78, 89, 123, 234, 345, 456, 567, 678, 789, 1234, 2345, 3456, 4567, 5678, 6789, 12345, 23456, 34567, 45678, 56789, 123456, 234567, 345678, 456789, 1234567, 2345678, 3456789, 12345678, 23456789, 123456789}},
		{58, 155, []int{67, 78, 89, 123}},
		{342, 353, []int{345}},
		{30099, 51208, []int{34567, 45678}},
		{178546104, 812704742, []int{}},
		{28932835, 733240848, []int{123456789}},
		{123456789, 1e15, []int{123456789}},
		{1, 30, []int{1, 2, 3, 4, 5, 6, 7, 8, 9, 12, 23}},
		{8511, 23553, []int{12345, 23456}},
		{851, 2355, []int{1234, 2345}},
	} {
		fmt.Println("---")

		if got := sequentialDigits(tc.low, tc.high); !slices.Equal(got, tc.want) {
			t.Fatalf("sequentialDigits(%v, %v) = %#v, want %v", tc.low, tc.high, got, tc.want)
		}
	}
}
