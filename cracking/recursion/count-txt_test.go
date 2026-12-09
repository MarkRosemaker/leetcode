package recursion

import (
	"os"
	"path/filepath"
	"testing"
)

func TestCountTxt(t *testing.T) {
	t.Parallel()

	dir := t.TempDir()
	for _, name := range []string{"a.txt", "b.md", "sub/c.txt", "sub/deeper/d.txt", "sub/e.go"} {
		path := filepath.Join(dir, filepath.FromSlash(name))
		if err := os.MkdirAll(filepath.Dir(path), 0o750); err != nil {
			t.Fatal(err)
		}

		if err := os.WriteFile(path, nil, 0o600); err != nil {
			t.Fatal(err)
		}
	}

	if got := countTxt(dir); got != 3 {
		t.Errorf("countTxt = %d, want 3", got)
	}
}

func TestFib(t *testing.T) {
	t.Parallel()

	for n, want := range []int{0, 1, 1, 2, 3, 5, 8, 13, 21, 34} {
		if got := fib(n); got != want {
			t.Errorf("fib(%d) = %d, want %d", n, got, want)
		}
	}
}
