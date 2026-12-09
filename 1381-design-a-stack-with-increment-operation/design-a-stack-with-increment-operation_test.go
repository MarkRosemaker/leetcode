package designastackwithincrementoperation

import (
	"math"
	"testing"
)

func TestPush(t *testing.T) {
	t.Parallel()

	const null = math.MaxInt

	for _, tc := range []struct {
		funcs []string
		input [][]int
		want  []int
	}{
		// CustomStack customStack = new CustomStack(3); // Stack is Empty []
		// customStack.push(1);                          // stack becomes [1]
		// customStack.push(2);                          // stack becomes [1, 2]
		// customStack.pop();                            // return 2 --> Return top of the stack 2, stack becomes [1]
		// customStack.push(2);                          // stack becomes [1, 2]
		// customStack.push(3);                          // stack becomes [1, 2, 3]
		// customStack.push(4);                          // stack still [1, 2, 3], Don't add another elements as size is 4
		// customStack.increment(5, 100);                // stack becomes [101, 102, 103]
		// customStack.increment(2, 100);                // stack becomes [201, 202, 103]
		// customStack.pop();                            // return 103 --> Return top of the stack 103, stack becomes [201, 202]
		// customStack.pop();                            // return 202 --> Return top of the stack 102, stack becomes [201]
		// customStack.pop();                            // return 201 --> Return top of the stack 101, stack becomes []
		// customStack.pop();                            // return -1 --> Stack is empty return -1.
		{
			[]string{"CustomStack", "push", "push", "pop", "push", "push", "push", "increment", "increment", "pop", "pop", "pop", "pop"},
			[][]int{{3}, {1}, {2}, {}, {2}, {3}, {4}, {5, 100}, {2, 100}, {}, {}, {}, {}},
			[]int{null, null, null, 2, null, null, null, null, null, 103, 202, 201, -1},
		},
	} {
		stack := Constructor(tc.input[0][0])

		input := tc.input[1:]
		want := tc.want[1:]
		for i, f := range tc.funcs[1:] {
			switch f {
			case "push":
				stack.Push(input[i][0])
			case "pop":
				if got := stack.Pop(); got != want[i] {
					t.Fatalf("Push() == %v, want %v", got, want[i])
				}
			case "increment":
				stack.Increment(input[i][0], input[i][1])
			default:
				t.Fatalf("unknown function %q", f)
			}
		}
	}
}
