package findthemostcommonresponse

import (
	"slices"
	"testing"
)

func TestFindCommonResponse(t *testing.T) {
	t.Parallel()

	for _, tc := range []struct {
		responses [][]string
		want      string
	}{
		// After removing duplicates within each list, responses = [["good", "ok"], ["ok", "bad", "good"], ["good"], ["bad"]].
		// "good" appears 3 times, "ok" appears 2 times, and "bad" appears 2 times.
		// Return "good" because it has the highest frequency.
		// Example 2:
		{[][]string{
			{"good", "ok", "good", "ok"},
			{"ok", "bad", "good", "ok", "ok"},
			{"good"},
			{"bad"},
		}, "good"},
		// After removing duplicates within each list we have responses = [["good", "ok"], ["ok", "bad"], ["bad", "notsure"], ["great", "good"]].
		// "bad", "good", and "ok" each occur 2 times.
		// The output is "bad" because it is the lexicographically smallest amongst the words with the highest frequency.
		{[][]string{
			{"good", "ok", "good"},
			{"ok", "bad"},
			{"bad", "notsure"},
			{"great", "good"},
		}, "bad"},
	} {
		responses := make([][]string, len(tc.responses))
		for i, resp := range tc.responses {
			responses[i] = slices.Clone(resp)
		}

		if got := findCommonResponse(responses); got != tc.want {
			t.Fatalf("findCommonResponse(%q) = %q, want %q", tc.responses, got, tc.want)
		}
	}
}
