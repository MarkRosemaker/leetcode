// Package wordsearch is LeetCode problem 79, Word Search.
//
// Return true if the word exists in the grid by constructing it from sequentially adjacent cells.
//
// https://leetcode.com/problems/word-search/
//
// Given an m x n grid of characters board and a string word, return true if word exists in the grid.
//
// The word can be constructed from letters of sequentially adjacent cells, where adjacent cells are horizontally or vertically neighboring. The same letter cell may not be used more than once.
//
// Constraints:
//
// - m == board.length
// - n = board[i].length
// - 1 <= m, n <= 6
// - 1 <= word.length <= 15
// - board and word consists of only lowercase and uppercase English letters.
//
// Follow up: Could you use search pruning to make your solution faster with a larger board?
package wordsearch

import "slices"

func exist(board [][]byte, word string) bool {
	// Approach: Use a depth-first search (DFS) approach with pruning to find the word in the grid.
	m := len(board)
	n := len(board[0])

	// record the frequency of the letters on the board
	freq := map[byte]int{}
	for row := range m {
		for col := range n {
			freq[board[row][col]]++
		}
	}

	lenWord := len(word)

	// if the first letter is more frequent than the last, reverse the word
	// this way we have fewer starting points
	if freq[word[0]] > freq[word[lenWord-1]] {
		wordBytes := []byte(word)
		slices.Reverse(wordBytes) // reverse the word in place
		word = string(wordBytes)
	}

	// subtract the letters of the word from the frequency
	for i := range lenWord {
		freq[word[i]]--
	}

	// early exit if a letter is more frequent in the word than on the board
	for i := range lenWord {
		if freq[word[i]] < 0 {
			return false
		}
	}

	var search func(row, col, pos int) bool

	search = func(row, col, i int) bool {
		if board[row][col] != word[i] {
			return false // letter does not match
		}

		if i+1 == lenWord {
			return true // we're done, no more letters to check
		}

		// mark as seen and restore after execution
		defer func(b byte) { board[row][col] = b }(board[row][col])

		board[row][col] = 0

		// continue search in all directions
		return (0 < row && search(row-1, col, i+1)) ||
			(0 < col && search(row, col-1, i+1)) ||
			(row < m-1 && search(row+1, col, i+1)) ||
			(col < n-1 && search(row, col+1, i+1))
	}

	for row := range m {
		for col := range n {
			if search(row, col, 0) {
				return true
			}
		}
	}

	return false
}
