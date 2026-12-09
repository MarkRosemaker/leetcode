package implementtrieprefixtree

import (
	"testing"
)

func TestTriePrefixTree(t *testing.T) {
	t.Parallel()

	null := false
	for _, tc := range []struct {
		funcs []string
		input [][]string
		want  []bool
	}{
		// Explanation
		// Trie trie = new Trie();
		// trie.insert("apple");
		// trie.search("apple");   // return True
		// trie.search("app");     // return False
		// trie.startsWith("app"); // return True
		// trie.insert("app");
		// trie.search("app");     // return True
		{
			[]string{"Trie", "insert", "search", "search", "startsWith", "insert", "search"},
			[][]string{{}, {"apple"}, {"apple"}, {"app"}, {"app"}, {"app"}, {"app"}},
			[]bool{null, null, true, false, true, null, true},
		},
		{
			[]string{"Trie", "insert", "search", "startsWith"},
			[][]string{{}, {"a"}, {"a"}, {"a"}},
			[]bool{null, null, true, true},
		},

		{
			[]string{"Trie", "search", "search", "startsWith", "startsWith"},
			[][]string{{}, {"apple"}, {""}, {""}, {"foo"}},
			[]bool{null, false, false, true, false},
		},
	} {
		obj := Constructor()
		for i, fun := range tc.funcs[1:] {
			in := tc.input[i+1][0]
			want := tc.want[i+1]
			switch fun {
			case "insert":
				obj.Insert(in)
			case "search":
				if got := obj.Search(in); got != want {
					t.Fatalf("obj.Search(%q) = %v, want %v", in, got, want)
				}
			case "startsWith":
				if got := obj.StartsWith(in); got != want {
					t.Fatalf("obj.StartsWith(%q) = %v, want %v", in, got, want)
				}
			default:
				t.Fatalf("unknown command %q", fun)
			}
		}
	}
}
