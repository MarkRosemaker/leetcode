package groupanagrams

import (
	"slices"
	"sort"
	"testing"
)

func TestGroupAnagrams(t *testing.T) {
	t.Parallel()

	for _, tc := range []struct {
		strs []string
		want [][]string
	}{
		// Explanation:
		// There is no string in strs that can be rearranged to form "bat".
		// The strings "nat" and "tan" are anagrams as they can be rearranged to form each other.
		// The strings "ate", "eat", and "tea" are anagrams as they can be rearranged to form each other.
		{
			[]string{"eat", "tea", "tan", "ate", "nat", "bat"},
			[][]string{{"bat"}, {"nat", "tan"}, {"ate", "eat", "tea"}},
		},
		{[]string{""}, [][]string{{""}}},
		{[]string{"a"}, [][]string{{"a"}}},
		{[]string{"z"}, [][]string{{"z"}}},
	} {
		got := groupAnagrams(tc.strs)
		sortGroups(got)
		sortGroups(tc.want)

		if !slices.EqualFunc(got, tc.want, slices.Equal) {
			t.Fatalf("groupAnagrams(%v) = %v, want %v", tc.strs, got, tc.want)
		}
	}
}

func sortGroups(groups [][]string) {
	// sort each group
	for _, group := range groups {
		sort.Strings(group)
	}

	sort.Slice(groups, func(i, j int) bool {
		// short groups first
		if l1, l2 := len(groups[i]), len(groups[j]); l1 != l2 {
			return l1 < l2
		}

		return groups[i][0] < groups[j][0]
		// return slices.Compare(groups[i], groups[j]) < 0
	})
}
