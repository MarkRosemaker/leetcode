package designaddandsearchwordsdatastructure

import (
	"testing"
)

func TestAddWord(t *testing.T) {
	t.Parallel()

	const null = false
	for _, tc := range []struct {
		funcs []string
		input [][]string
		want  []bool
	}{
		// WordDictionary wordDictionary = new WordDictionary();
		// wordDictionary.addWord("bad");
		// wordDictionary.addWord("dad");
		// wordDictionary.addWord("mad");
		// wordDictionary.search("pad"); // return False
		// wordDictionary.search("bad"); // return True
		// wordDictionary.search(".ad"); // return True
		// wordDictionary.search("b.."); // return True
		{
			[]string{"WordDictionary", "addWord", "addWord", "addWord", "search", "search", "search", "search"},
			[][]string{{}, {"bad"}, {"dad"}, {"mad"}, {"pad"}, {"bad"}, {".ad"}, {"b.."}},
			[]bool{null, null, null, null, false, true, true, true},
		},

		{
			[]string{"WordDictionary", "addWord", "search", "addWord", "search"},
			[][]string{{}, {"dad"}, {"d.f"}, {"daf"}, {"d.f"}},
			[]bool{null, null, false, null, true},
		},
	} {
		wd := Constructor()
		for i, fun := range tc.funcs[1:] {
			word := tc.input[i+1][0]
			want := tc.want[i+1]
			switch fun {
			case "addWord":
				wd.AddWord(word)
			case "search":
				if got := wd.Search(word); got != want {
					t.Fatalf("wd.Search(%q) == %v, want %v", word, got, want)
				}
			default:
				t.Fatalf("unknown function %q", fun)
			}
		}
	}
}
