package romantointeger

import "testing"

func TestRomanToInt(t *testing.T) {
	t.Parallel()

	for _, tc := range []struct {
		s    string
		want int
	}{
		{"III", 3},
		{"IV", 4},
		{"IX", 9},
		// L = 50, V= 5, III = 3.
		{"LVIII", 58},
		// M = 1000, CM = 900, XC = 90 and IV = 4.
		{"MCMXCIV", 1994},
	} {
		if got := romanToInt(tc.s); got != tc.want {
			t.Fatalf("romanToInt(%q) = %v, want %v", tc.s, got, tc.want)
		}
	}
}
