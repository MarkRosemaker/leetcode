// Package peoplewhoselistoffavoritecompaniesisnotasubsetofanotherlist is LeetCode problem 1452, People Whose List of Favorite Companies Is Not a Subset of Another List.
//
// Return the people whose list of favorite companies is not a subset of anyone else's.
//
// https://leetcode.com/problems/people-whose-list-of-favorite-companies-is-not-a-subset-of-another-list/
//
// Given the array favoriteCompanies where favoriteCompanies[i] is the list of favorites companies for the ith person (indexed from 0).
//
// Return the indices of people whose list of favorite companies is not a subset of any other list of favorites companies. You must return the indices in increasing order.
//
// Constraints:
//
// - 1 <= favoriteCompanies.length <= 100
// - 1 <= favoriteCompanies[i].length <= 500
// - 1 <= favoriteCompanies[i][j].length <= 20
// - All strings in favoriteCompanies[i] are distinct.
// - All lists of favorite companies are distinct, that is, If we sort alphabetically each list then favoriteCompanies[i] != favoriteCompanies[j].
// - All strings consist of lowercase English letters only.
package peoplewhoselistoffavoritecompaniesisnotasubsetofanotherlist

import (
	"slices"
	"sort"
)

func peopleIndexes(favoriteCompanies [][]string) []int {
	// Approach: Turn each list into a set, sort by size, and check each set against the strictly larger ones for being a subset.
	// Make it easy to compare sets by creating a map for each one
	sets := make([]Set, len(favoriteCompanies))
	for pos, set := range favoriteCompanies {
		m := make(map[string]struct{}, len(set))
		for _, v := range set {
			m[v] = struct{}{}
		}

		sets[pos] = Set{pos: pos, m: m}
	}

	// Sort sets by size in order to gain time when comparing
	sort.Slice(sets, func(i, j int) bool { return len(sets[i].m) < len(sets[j].m) })

	var res []int

SETS:
	for _, set := range sets {
		// The sets are sorted by size.
		// We start at the end and stop when we have encoutered a list with the same size.
		// Since every list is unique, we do not need to compare lists of the same size.
		for i := len(sets) - 1; len(set.m) < len(sets[i].m); i-- {
			if set.isSubsetOf(sets[i]) {
				continue SETS
			}
		}

		res = append(res, set.pos)
	}

	// return the indices in increasing order.
	slices.Sort(res)

	return res
}

// Set is a person's favorite companies, with the person's index.
type Set struct {
	pos int
	m   map[string]struct{}
}

func (s Set) isSubsetOf(set Set) bool {
	for v := range s.m {
		if _, exists := set.m[v]; !exists {
			return false
		}
	}

	return true
}
