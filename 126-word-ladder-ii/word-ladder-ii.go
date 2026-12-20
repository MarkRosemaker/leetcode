// Package wordladderii is LeetCode problem 126, Word Ladder II.
//
// Return all shortest transformation sequences from beginWord to endWord, changing one letter at a time.
//
// https://leetcode.com/problems/word-ladder-ii/
//
// A transformation sequence from word beginWord to word endWord using a dictionary wordList is a sequence of words beginWord -> s_1 -> s_2 -> ... -> s_k such that:
//
// - Every adjacent pair of words differs by a single letter.
// - Every s_i for 1 <= i <= k is in wordList. Note that beginWord does not need to be in wordList.
// - s_k == endWord
//
// Given two words, beginWord and endWord, and a dictionary wordList, return all the shortest transformation sequences from beginWord to endWord, or an empty list if no such sequence exists. Each sequence should be returned as a list of the words [beginWord, s_1, s_2, ..., s_k].
//
// Constraints:
//
// - 1 <= beginWord.length <= 5
// - endWord.length == beginWord.length
// - 1 <= wordList.length <= 500
// - wordList[i].length == beginWord.length
// - beginWord, endWord, and wordList[i] consist of lowercase English letters.
// - beginWord != endWord
// - All the words in wordList are unique.
// - The sum of all shortest transformation sequences does not exceed 10^5.
package wordladderii

func findLadders(beginWord, endWord string, wordList []string) [][]string {
	// Approach: Use BFS from the begin word, recording all parents at the shortest distance, then backtrack from the end word to build paths.
	n := len(wordList)

	// Distance (level) from beginWord for each word in wordList
	distances := make([]int, n)
	// Indices of previous words in shortest paths
	parents := make([][]int, n)
	// BFS queue holding indices in wordList
	queue := make([]int, 0, n)

	prevIdx := -1         // Index of the previous word (-1 for beginWord)
	currWord := beginWord // Current word
	currDist := 1         // Current distance from beginWord
	endIdx := -1          // Index of endWord in wordList, if found

	// BFS to build shortest transformation paths graph
	for {
		for i, word := range wordList {
			// If this word was already reached at a lower distance, skip it
			if 0 < distances[i] && distances[i] < currDist {
				continue
			}

			// Only consider adjacent words (differ by 1 letter)
			if !isAdjacent(currWord, word) {
				continue
			}

			// First time visiting this word, enqueue it
			if distances[i] == 0 {
				queue = append(queue, i)
			}

			// Update distance and record parent
			distances[i] = currDist
			parents[i] = append(parents[i], prevIdx)
		}

		if len(queue) == 0 {
			break // No more paths to explore
		}

		// Dequeue the next word to explore
		prevIdx = queue[0]
		queue = queue[1:]
		currWord = wordList[prevIdx]
		currDist = distances[prevIdx] + 1

		// If we have reached endWord, record its index and stop
		if wordList[prevIdx] == endWord {
			endIdx = prevIdx
			break
		}
	}

	if endIdx == -1 {
		return nil // No transformation found
	}

	var res [][]string

	// Recursively reconstruct all shortest paths from endWord to beginWord
	var backtrack func(idx int, path []string)

	backtrack = func(idx int, path []string) {
		if idx == -1 {
			// Path complete, reverse to start from beginWord
			sequence := make([]string, len(path)+1)
			sequence[0] = beginWord
			for i := range path {
				sequence[i+1] = path[len(path)-1-i]
			}

			res = append(res, sequence)

			return
		}

		// Add the current word to the path and recurse for each parent index
		path = append(path, wordList[idx])
		for _, parentIdx := range parents[idx] {
			backtrack(parentIdx, path)
		}
	}

	// Collect all shortest paths from beginWord to endWord using backtracking
	backtrack(endIdx, nil)

	return res
}

// isAdjacent returns true if a and b differ by exactly one character.
func isAdjacent(a, b string) bool {
	for i := range a {
		if a[i] == b[i] {
			continue // same letter
		}

		// We now know a[:i] == b[:i], we need to check the rest.
		return a[i+1:] == b[i+1:]
	}

	// If we reach here, the strings are identical
	return false
}
