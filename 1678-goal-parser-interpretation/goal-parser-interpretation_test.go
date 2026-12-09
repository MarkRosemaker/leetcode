package goalparserinterpretation

import "testing"

func TestInterpret(t *testing.T) {
	t.Parallel()

	for _, tc := range []struct {
		command string
		want    string
	}{
		// The Goal Parser interprets the command as follows:
		// G -> G
		// () -> o
		// (al) -> al
		// The final concatenated result is "Goal".
		{"G()(al)", "Goal"},
		{"G()()()()(al)", "Gooooal"},
		{"(al)G(al)()()G", "alGalooG"},
	} {
		if got := interpret(tc.command); got != tc.want {
			t.Fatalf("interpret(%q) = %q, want %q", tc.command, got, tc.want)
		}
	}
}
