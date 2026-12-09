package insertdeletegetrandomo1

import (
	"fmt"
	"slices"
	"testing"
)

func TestInsert(t *testing.T) {
	t.Parallel()

	for _, tc := range []struct {
		funcs []string
		vals  [][]int
		want  []any
	}{
		// RandomizedSet randomizedSet = new RandomizedSet();
		// randomizedSet.insert(1); // Inserts 1 to the set. Returns true as 1 was inserted successfully.
		// randomizedSet.remove(2); // Returns false as 2 does not exist in the set.
		// randomizedSet.insert(2); // Inserts 2 to the set, returns true. Set now contains [1,2].
		// randomizedSet.getRandom(); // getRandom() should return either 1 or 2 randomly.
		// randomizedSet.remove(1); // Removes 1 from the set, returns true. Set now contains [2].
		// randomizedSet.insert(2); // 2 was already in the set, so return false.
		// randomizedSet.getRandom(); // Since 2 is the only number in the set, getRandom() will always return 2.
		{
			[]string{"RandomizedSet", "insert", "remove", "insert", "getRandom", "remove", "insert", "getRandom"},
			[][]int{{}, {1}, {2}, {2}, {}, {1}, {2}, {}},
			[]any{nil, true, false, true, []int{1, 2}, true, false, 2},
		},
		{
			[]string{
				"RandomizedSet",
				"insert", "remove", "insert", "remove",
				"getRandom", "getRandom", "getRandom", "getRandom", "getRandom", "getRandom", "getRandom", "getRandom", "getRandom", "getRandom",
			},
			[][]int{
				{},
				{0},
				{0},
				{-1},
				{0},
				{},
				{},
				{},
				{},
				{},
				{},
				{},
				{},
				{},
				{},
			},
			[]any{
				nil,
				true, true, true, false,
				-1, -1, -1, -1, -1, -1, -1, -1, -1, -1,
			},
		},
	} {
		fmt.Println("------")

		rs := Constructor()
		for i, f := range tc.funcs[1:] {
			want := tc.want[i+1]

			switch f {
			case "insert":
				in := tc.vals[i+1][0]
				if got := rs.Insert(in); got != want.(bool) {
					t.Fatalf("Insert(%v) = %v, want %v", in, got, want)
				}
			case "remove":
				in := tc.vals[i+1][0]
				if got := rs.Remove(in); got != want.(bool) {
					t.Fatalf("Remove(%v) = %v, want %v", in, got, want)
				}
			case "getRandom":
				switch want := want.(type) {
				case int:
					if got := rs.GetRandom(); got != want {
						t.Fatalf("GetRandom() = %v, want %v", got, want)
					}
				case []int:
					remaining := slices.Clone(want)
					for len(remaining) > 0 {
						got := rs.GetRandom()
						if i := slices.Index(remaining, got); i != -1 {
							remaining = slices.Delete(remaining, i, i+1)
							continue
						}

						if !slices.Contains(want, got) {
							t.Fatalf("GetRandom() = %v, want %v", got, want)
						}
					}
				}
			}
		}
	}
}
