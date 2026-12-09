package minstack

import (
	"fmt"
	"math"
	"testing"
)

func TestPush(t *testing.T) {
	t.Parallel()

	const null = math.MaxInt
	for _, tc := range []struct {
		funcs []string
		vals  [][]int
		want  []int
	}{
		// MinStack minStack = new MinStack();
		// minStack.push(-2);
		// minStack.push(0);
		// minStack.push(-3);
		// minStack.getMin(); // return -3
		// minStack.pop();
		// minStack.top();    // return 0
		// minStack.getMin(); // return -2
		{[]string{"MinStack", "push", "push", "push", "getMin", "pop", "top", "getMin"}, [][]int{{}, {-2}, {0}, {-3}, {}, {}, {}, {}}, []int{null, null, null, null, -3, null, 0, -2}},

		{[]string{"MinStack", "push", "push", "push", "getMin", "top", "pop", "getMin"}, [][]int{{}, {-2}, {0}, {-1}, {}, {}, {}, {}}, []int{null, null, null, null, -2, -1, null, -2}},
	} {
		fmt.Println("----")

		stack := Constructor()
		for i, f := range tc.funcs[1:] {
			switch f {
			case "push":
				stack.Push(tc.vals[i+1][0])
			case "getMin":
				if want, got := tc.want[i+1], stack.GetMin(); got != want {
					t.Fatalf("GetMin() = %v, want %v", got, want)
				}
			case "pop":
				stack.Pop()
			case "top":
				if want, got := tc.want[i+1], stack.Top(); got != want {
					t.Fatalf("Top() = %v, want %v", got, want)
				}
			default:
				t.Fatalf("unknown func %q", f)
			}
		}
	}
}
