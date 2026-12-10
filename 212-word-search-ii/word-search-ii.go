// Package wordsearchii is LeetCode problem 212, Word Search II.
//
// Return all words from the list that can be constructed from letters of sequentially adjacent cells on the board.
//
// https://leetcode.com/problems/word-search-ii/
//
// Given an m x n board of characters and a list of strings words, return all words on the board.
//
// Each word must be constructed from letters of sequentially adjacent cells, where adjacent cells are horizontally or vertically neighboring. The same letter cell may not be used more than once in a word.
//
// Constraints:
//
// - m == board.length
// - n == board[i].length
// - 1 <= m, n <= 12
// - board[i][j] is a lowercase English letter.
// - 1 <= words.length <= 3 * 10^4
// - 1 <= words[i].length <= 10
// - words[i] consists of lowercase English letters.
// - All the strings of words are unique.
package wordsearchii

func findWords(board [][]byte, words []string) []string {
	// Approach: Use a trie to store words and backtracking to search for valid words on the board.
	tr := newTrie()
	for _, word := range words {
		tr.insert(word)
	}

	m, n := len(board), len(board[0])

	// record which two letter combinations are valid
	has := map[[2]byte]bool{}
	for r := range m {
		for c := range n - 1 {
			has[[2]byte{board[r][c], board[r][c+1]}] = true
		}
	}

	for r := range m - 1 {
		for c := range n {
			has[[2]byte{board[r][c], board[r+1][c]}] = true
		}
	}

WORDS:
	for _, word := range words {
		for i := range len(word) - 1 {
			if a, b := word[i], word[i+1]; !has[[2]byte{a, b}] && !has[[2]byte{b, a}] {
				continue WORDS
			}
		}

		tr.insert(word)
	}

	res := []string{}

	var dp func(t *trie, i, j int, word []byte)

	dp = func(t *trie, i, j int, word []byte) {
		if i == m || j == n || i == -1 || j == -1 || board[i][j] == 0 {
			return // index out of range or already seen
		}

		// get the character on the position of the board
		c := board[i][j]

		// check if we can continue constructing a valid word
		node := t.nodes[c-'a']
		if node == nil {
			return
		}

		word = append(word, c) // valid character, add to word

		if node.word != "" {
			res = append(res, node.word)
			tr.remove(node.word)
		}

		// mark position as seen and check adjacent squares
		board[i][j] = 0
		dp(node, i+1, j, word)
		dp(node, i, j+1, word)
		dp(node, i-1, j, word)
		dp(node, i, j-1, word)
		board[i][j] = c // unmark because we are backtracking
	}

	for i := range m {
		for j := range n {
			dp(tr, i, j, nil)
		}
	}

	return res
}

const numChars = 'z' - 'a' + 1

type trie struct {
	nodes [numChars]*trie
	word  string
}

func newTrie() *trie { return &trie{nodes: [numChars]*trie{}} }

func (t *trie) insert(word string) {
	n := t
	for _, c := range []byte(word) {
		idx := c - 'a'
		if n.nodes[idx] == nil {
			n.nodes[idx] = newTrie()
		}

		n = n.nodes[idx]
	}

	n.word = word
}

func (t *trie) remove(word string) {
	if len(word) == 0 {
		t.word = ""
		return
	}

	idx := word[0] - 'a'
	child := t.nodes[idx]
	child.remove(word[1:])

	for _, n := range child.nodes {
		if n != nil {
			return // child is not empty
		}
	}

	t.nodes[idx] = nil // remove child
}
