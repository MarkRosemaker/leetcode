package reconstructoriginaldigitsfromenglish

import "testing"

func TestOriginalDigits(t *testing.T) {
	t.Parallel()

	for _, tc := range []struct {
		s    string
		want string
	}{
		{"owoztneoer", "012"},
		{"fviefuro", "45"},

		{"zerozero", "00"},
	} {
		if got := originalDigits(tc.s); got != tc.want {
			t.Fatalf("originalDigits(%q) = %q, want %q", tc.s, got, tc.want)
		}
	}
}
