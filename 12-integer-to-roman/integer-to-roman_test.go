package integertoroman

import "testing"

func TestIntToRoman(t *testing.T) {
	t.Parallel()

	for _, tc := range []struct {
		num  int
		want string
	}{
		// 3000 = MMM as 1000 (M) + 1000 (M) + 1000 (M)
		//  700 = DCC as 500 (D) + 100 (C) + 100 (C)
		//   40 = XL as 10 (X) less of 50 (L)
		//    9 = IX as 1 (I) less of 10 (X)
		// Note: 49 is not 1 (I) less of 50 (L) because the conversion is based on decimal places
		{3749, "MMMDCCXLIX"},
		{3, "III"},
		{4, "IV"},
		{9, "IX"},
		// L = 50, V = 5, III = 3.
		{58, "LVIII"},
		// M = 1000, CM = 900, XC = 90 and IV = 4.
		{1994, "MCMXCIV"},
	} {
		if got := intToRoman(tc.num); got != tc.want {
			t.Fatalf("intToRoman(%v) = %q, want %q", tc.num, got, tc.want)
		}

		if got := intToRoman2(tc.num); got != tc.want {
			t.Fatalf("intToRoman2(%v) = %q, want %q", tc.num, got, tc.want)
		}
	}
}
