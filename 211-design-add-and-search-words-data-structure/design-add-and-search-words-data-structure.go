// Package designaddandsearchwordsdatastructure is LeetCode problem 211, Design Add and Search Words Data Structure.
//
// WordDictionary adds words and searches them, with '.' as a wildcard.
//
// https://leetcode.com/problems/design-add-and-search-words-data-structure/
//
// Design a data structure that supports adding new words and finding if a string matches any previously added string.
//
// Implement the WordDictionary class:
//
// - WordDictionary() Initializes the object.
// - void addWord(word) Adds word to the data structure, it can be matched later.
// - bool search(word) Returns true if there is any string in the data structure that matches word or false otherwise. word may contain dots '.' where dots can be matched with any letter.
//
// Constraints:
//
// - 1 <= word.length <= 25
// - word in addWord consists of lowercase English letters.
// - word in search consist of '.' or lowercase English letters.
// - There will be at most 2 dots in word for search queries.
// - At most 10^4 calls will be made to addWord and search.
package designaddandsearchwordsdatastructure

import "slices"

// WordDictionary is the design the problem asks for.
type WordDictionary struct {
	// Approach: Use a trie data structure to store words and support search with '.' wildcard for any letter.
	nodes []*trie
	ch    rune
	isEnd bool
}

type trie = WordDictionary

// Constructor returns a new WordDictionary.
func Constructor() WordDictionary { return WordDictionary{nodes: []*trie{}} }

// AddWord implements the problem's addWord.
func (w *WordDictionary) AddWord(word string) {
	n := w
	for _, c := range word {
		if idx := slices.IndexFunc(n.nodes, matches(c)); idx != -1 {
			n = n.nodes[idx]
			continue
		}

		newNode := &WordDictionary{ch: c, nodes: make([]*WordDictionary, 0)}
		n.nodes = append(n.nodes, newNode)
		n = newNode
	}

	n.isEnd = true
}

// Search implements the problem's search.
func (w WordDictionary) Search(word string) bool {
	n := &w
	for i, c := range word {
		if c == '.' {
			for _, node := range n.nodes {
				if node.Search(word[i+1:]) {
					return true
				}
			}

			return false
		}

		if idx := slices.IndexFunc(n.nodes, matches(c)); idx != -1 {
			n = n.nodes[idx]
			continue
		}

		return false
	}

	return n.isEnd
}

func matches(c rune) func(node *WordDictionary) bool {
	return func(node *WordDictionary) bool { return node.ch == c }
}
