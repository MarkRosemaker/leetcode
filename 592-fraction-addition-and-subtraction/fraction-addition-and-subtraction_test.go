package fractionadditionandsubtraction

import "testing"

func TestFractionAddition(t *testing.T) {
	t.Parallel()

	for _, tc := range []struct {
		expression string
		want       string
	}{
		{"-1/2+1/2", "0/1"},
		{"-1/2+1/2+1/3", "1/3"},
		{"1/3-1/2", "-1/6"},
		{"5/3+1/3", "2/1"},
		{"-5/2+10/3+7/9", "29/18"},
	} {
		if got := fractionAddition(tc.expression); got != tc.want {
			t.Fatalf("fractionAddition(%q) = %q, want %q", tc.expression, got, tc.want)
		}
	}
}
