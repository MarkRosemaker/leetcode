// Package implementtrieprefixtree is LeetCode problem 208, Implement Trie (Prefix Tree).
//
// Trie is a prefix tree with insert, search, and startsWith methods.
//
// https://leetcode.com/problems/implement-trie-prefix-tree/
//
// A trie (https://en.wikipedia.org/wiki/Trie) (pronounced as "try") or prefix tree is a tree data structure used to efficiently store and retrieve keys in a dataset of strings. There are various applications of this data structure, such as autocomplete and spellchecker.
//
// Implement the Trie class:
//
// - Trie() Initializes the trie object.
// - void insert(String word) Inserts the string word into the trie.
// - boolean search(String word) Returns true if the string word is in the trie (i.e., was inserted before), and false otherwise.
// - boolean startsWith(String prefix) Returns true if there is a previously inserted string word that has the prefix `prefix`, and false otherwise.
//
// Constraints:
//
// - 1 <= word.length, prefix.length <= 2000
// - word and prefix consist only of lowercase English letters.
// - At most 3 * 10^4 calls in total will be made to insert, search, and startsWith.
package implementtrieprefixtree

const numChars = 'z' - 'a' + 1

// Trie is the design the problem asks for.
type Trie struct {
	// Approach: Use a tree data structure where each node represents a character, supporting efficient insertion and lookup.
	isEnd bool
	nodes [numChars]*Trie
}

// Constructor returns a new Trie.
func Constructor() Trie { return Trie{nodes: [numChars]*Trie{}} }

// Insert inserts the string word into the trie.
func (t *Trie) Insert(word string) {
	n := t
	for _, c := range word {
		idx := c - 'a'
		if n.nodes[idx] == nil {
			n.nodes[idx] = &Trie{nodes: [numChars]*Trie{}}
		}

		n = n.nodes[idx]
	}

	n.isEnd = true
}

// Search returns true if the string word is in the trie (i.e., was inserted before), and false otherwise.
func (t Trie) Search(word string) bool {
	n := &t

	for _, c := range word {
		if n = n.nodes[c-'a']; n == nil {
			return false
		}
	}

	return n.isEnd
}

// StartsWith returns true if there is a previously inserted string word that has the prefix prefix, and false otherwise.
func (t Trie) StartsWith(prefix string) bool {
	n := &t

	for _, c := range prefix {
		if n = n.nodes[c-'a']; n == nil {
			return false
		}
	}

	return true
}
