package minimumnumberofoperationstoconverttime

import (
	"testing"
)

func TestConvertTime(t *testing.T) {
	t.Parallel()

	for _, tc := range []struct {
		current string
		correct string
		want    int
	}{
		// Explanation:
		// We can convert current to correct in 3 operations as follows:
		// - Add 60 minutes to current. current becomes "03:30".
		// - Add 60 minutes to current. current becomes "04:30".
		// - Add 5 minutes to current. current becomes "04:35".
		// It can be proven that it is not possible to convert current to correct in fewer than 3 operations.
		{"02:30", "04:35", 3},
		// Explanation: We only have to add one minute to current, so the minimum number of operations needed is 1.
		{"11:00", "11:01", 1},
	} {
		if got := convertTime(tc.current, tc.correct); got != tc.want {
			t.Fatalf("convertTime(%v, %v) = %v, want %v", tc.current, tc.correct, got, tc.want)
		}
	}
}
