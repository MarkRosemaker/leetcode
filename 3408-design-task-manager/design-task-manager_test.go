package designtaskmanager

import (
	"testing"
)

func TestTaskManager(t *testing.T) {
	t.Parallel()

	for _, tc := range []struct {
		init  [][]int
		funcs []string
		input [][]int
		want  []int
	}{
		// Explanation
		// TaskManager taskManager = new TaskManager([[1, 101, 10], [2, 102, 20], [3, 103, 15]]); // Initializes with three tasks for Users 1, 2, and 3.
		// taskManager.add(4, 104, 5); // Adds task 104 with priority 5 for User 4.
		// taskManager.edit(102, 8); // Updates priority of task 102 to 8.
		// taskManager.execTop(); // return 3. Executes task 103 for User 3.
		// taskManager.rmv(101); // Removes task 101 from the system.
		// taskManager.add(5, 105, 15); // Adds task 105 with priority 15 for User 5.
		// taskManager.execTop(); // return 5. Executes task 105 for User 5.
		{
			[][]int{{1, 101, 10}, {2, 102, 20}, {3, 103, 15}},
			[]string{"add", "edit", "execTop", "rmv", "add", "execTop"},
			[][]int{{4, 104, 5}, {102, 8}, nil, {101}, {5, 105, 15}, nil},
			[]int{3, 5},
		},
		{
			nil,
			[]string{"execTop"},
			[][]int{nil},
			[]int{-1},
		},
		{
			[][]int{{3, 12, 11}, {6, 2, 46}, {2, 1, 46}, {5, 23, 21}},
			[]string{"execTop", "execTop", "execTop", "execTop", "execTop"},
			[][]int{nil, nil, nil, nil, nil},
			[]int{6, 2, 5, 3, -1},
		},
		{
			[][]int{{10, 4, 10}, {10, 0, 6}, {5, 23, 50}, {3, 29, 50}, {2, 15, 9}},
			[]string{"execTop"},
			[][]int{nil},
			[]int{3},
		},
		{
			// remove first
			[][]int{{3, 12, 11}, {6, 2, 46}, {2, 1, 46}, {5, 23, 21}},
			[]string{"rmv", "execTop", "execTop", "execTop", "execTop"},
			[][]int{{2}, nil, nil, nil, nil},
			[]int{2, 5, 3, -1},
		},
		{
			// remove from the middle
			[][]int{{3, 12, 11}, {6, 2, 46}, {2, 1, 46}, {5, 23, 21}},
			[]string{"rmv", "execTop", "execTop", "execTop", "execTop"},
			[][]int{{23}, nil, nil, nil, nil},
			[]int{6, 2, 3, -1},
		},
		{
			// remove last
			[][]int{{3, 12, 11}, {6, 2, 46}, {2, 1, 46}, {5, 23, 21}},
			[]string{"rmv", "execTop", "execTop", "execTop", "execTop"},
			[][]int{{12}, nil, nil, nil, nil},
			[]int{6, 2, 5, -1},
		},
	} {
		tm := NewTaskManager(tc.init)

		wantIdx := 0
		for i, f := range tc.funcs {
			input := tc.input[i]
			switch f {
			case "add":
				tm.Add(input[0], input[1], input[2])
			case "edit":
				tm.Edit(input[0], input[1])
			case "execTop":
				want := tc.want[wantIdx]
				if got := tm.ExecTop(); got != want {
					t.Fatalf("tm.ExecTop() = %v, want %v", got, want)
				}

				wantIdx++
			case "rmv":
				tm.Rmv(input[0])
			default:
				t.Fatalf("unknown func %q", f)
			}
		}
	}
}
