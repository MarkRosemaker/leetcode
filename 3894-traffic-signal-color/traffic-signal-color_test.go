package trafficsignalcolor

import (
	"testing"
)

func TestFoo(t *testing.T) {
	t.Parallel()

	for _, tc := range []struct {
		timer int
		want  string
	}{
		// Since timer = 60, and 30 < timer <= 90, the answer is "Red".
		{60, "Red"},
		// Since timer = 5, it does not satisfy any of the given conditions, the answer is "Invalid".
		{5, "Invalid"},
	} {
		if got := trafficSignal(tc.timer); got != tc.want {
			t.Errorf("trafficSignal(%d)=%s, want=%s", tc.timer, got, tc.want)
		}
	}
}
