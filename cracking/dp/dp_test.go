package dp

import "testing"

func TestFib(t *testing.T) {
	for n, want := range []int{0, 1, 1, 2, 3, 5, 8, 13, 21, 34} {
		if got := fib(n); got != want {
			t.Fatalf("fib(%d) = %d; want %d", n, got, want)
		}
	}
}
