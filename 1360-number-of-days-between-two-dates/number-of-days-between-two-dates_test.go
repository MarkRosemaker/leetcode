package numberofdaysbetweentwodates

import "testing"

func TestDaysBetweenDates(t *testing.T) {
	t.Parallel()

	for _, tc := range []struct {
		date1 string
		date2 string
		want  int
	}{
		{"2019-06-29", "2019-06-30", 1},
		{"2020-01-15", "2019-12-31", 15},

		{"1971-06-29", "2010-09-23", 14331},
		{"2074-09-12", "1983-01-08", 33485},
		{"2100-09-22", "1991-03-12", 40006},
		{"2009-08-18", "2080-08-08", 25923},
	} {
		if got := daysBetweenDates(tc.date1, tc.date2); got != tc.want {
			t.Fatalf("daysBetweenDates(%q, %q) = %v, want %v", tc.date1, tc.date2, got, tc.want)
		}
	}
}
