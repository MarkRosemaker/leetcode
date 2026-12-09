package examroom

import (
	"math"
	"testing"
)

func TestSeat(t *testing.T) {
	t.Parallel()

	const null = math.MaxInt

	for _, tc := range []struct {
		funcs []string
		input [][]int
		want  []int
	}{
		// ExamRoom examRoom = new ExamRoom(10);
		// examRoom.seat(); // return 0, no one is in the room, then the student sits at seat number 0.
		// examRoom.seat(); // return 9, the student sits at the last seat number 9.
		// examRoom.seat(); // return 4, the student sits at the last seat number 4.
		// examRoom.seat(); // return 2, the student sits at the last seat number 2.
		// examRoom.leave(4);
		// examRoom.seat(); // return 5, the student sits at the last seat number 5.
		{
			[]string{"ExamRoom", "seat", "seat", "seat", "seat", "leave", "seat"},
			[][]int{{10}, {}, {}, {}, {}, {4}, {}},
			[]int{null, 0, 9, 4, 2, null, 5},
		},
		{
			[]string{"ExamRoom", "seat", "seat", "seat", "leave", "leave"},
			[][]int{{10}, {}, {}, {}, {0}, {4}},
			[]int{null, 0, 9, 4, null, null},
		},
		{
			[]string{"ExamRoom", "seat", "seat", "seat", "leave", "leave", "seat", "seat", "seat", "seat", "seat", "seat", "seat", "seat", "seat", "leave", "leave", "seat", "seat", "leave", "seat", "leave", "seat", "leave", "seat", "leave", "seat", "leave", "leave", "seat", "seat", "leave", "leave", "seat", "seat", "leave"},
			[][]int{{10}, {}, {}, {}, {0}, {4}, {}, {}, {}, {}, {}, {}, {}, {}, {}, {0}, {4}, {}, {}, {7}, {}, {3}, {}, {3}, {}, {9}, {}, {0}, {8}, {}, {}, {0}, {8}, {}, {}, {2}},
			[]int{null, 0, 9, 4, null, null, 0, 4, 2, 6, 1, 3, 5, 7, 8, null, null, 0, 4, null, 7, null, 3, null, 3, null, 9, null, null, 0, 8, null, null, 0, 8, null},
		},
	} {
		room := Constructor(tc.input[0][0])

		input := tc.input[1:]
		want := tc.want[1:]

		for i, f := range tc.funcs[1:] {
			switch f {
			case "seat":
				if got := room.Seat(); got != want[i] {
					t.Fatalf("Seat() = %v, want %v", got, want[i])
				}
			case "leave":
				room.Leave(input[i][0])
			default:
				t.Fatalf("unknown function %q", f)
			}
		}
	}
}
