package exclusivetimeoffunctions

import (
	"slices"
	"testing"
)

func TestExclusiveTime(t *testing.T) {
	t.Parallel()

	for _, tc := range []struct {
		n    int
		logs []string
		want []int
	}{
		// Function 0 starts at the beginning of time 0, then it executes 2 for units of time and reaches the end of time 1.
		// Function 1 starts at the beginning of time 2, executes for 4 units of time, and ends at the end of time 5.
		// Function 0 resumes execution at the beginning of time 6 and executes for 1 unit of time.
		// So function 0 spends 2 + 1 = 3 units of total time executing, and function 1 spends 4 units of total time executing.
		{2, []string{"0:start:0", "1:start:2", "1:end:5", "0:end:6"}, []int{3, 4}},
		// Function 0 starts at the beginning of time 0, executes for 2 units of time, and recursively calls itself.
		// Function 0 (recursive call) starts at the beginning of time 2 and executes for 4 units of time.
		// Function 0 (initial call) resumes execution then immediately calls itself again.
		// Function 0 (2nd recursive call) starts at the beginning of time 6 and executes for 1 unit of time.
		// Function 0 (initial call) resumes execution at the beginning of time 7 and executes for 1 unit of time.
		// So function 0 spends 2 + 4 + 1 + 1 = 8 units of total time executing.
		{1, []string{"0:start:0", "0:start:2", "0:end:5", "0:start:6", "0:end:6", "0:end:7"}, []int{8}},
		// Function 0 starts at the beginning of time 0, executes for 2 units of time, and recursively calls itself.
		// Function 0 (recursive call) starts at the beginning of time 2 and executes for 4 units of time.
		// Function 0 (initial call) resumes execution then immediately calls function 1.
		// Function 1 starts at the beginning of time 6, executes 1 units of time, and ends at the end of time 6.
		// Function 0 resumes execution at the beginning of time 6 and executes for 2 units of time.
		// So function 0 spends 2 + 4 + 1 = 7 units of total time executing, and function 1 spends 1 unit of total time executing.
		{2, []string{"0:start:0", "0:start:2", "0:end:5", "1:start:6", "1:end:6", "0:end:7"}, []int{7, 1}},
		{2, []string{"0:start:0", "0:start:2", "0:end:5", "1:start:7", "1:end:7", "0:end:8"}, []int{8, 1}},
		{1, []string{"0:start:0", "0:end:0"}, []int{1}},
	} {
		if got := exclusiveTime(tc.n, tc.logs); !slices.Equal(got, tc.want) {
			t.Fatalf("exclusiveTime(%v, %v) = %v, want %v", tc.n, tc.logs, got, tc.want)
		}
	}
}
