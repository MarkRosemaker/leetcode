// Package aliendictionary is LeetCode problem 269, Alien Dictionary.
//
// Return the order of the letters of an alien language from its sorted dictionary, or "" if there is none.
//
// https://leetcode.com/problems/alien-dictionary/
//
// There is a new alien language that uses the English alphabet. However, the order of the letters is unknown to you.
//
// You are given a list of strings words from the alien language's dictionary. Now it is claimed that the strings in words are sorted lexicographically by the rules of this new language.
//
// If this claim is incorrect, and the given arrangement of string in words cannot correspond to any order of letters, return "".
//
// Otherwise, return a string of the unique letters in the new alien language sorted in lexicographically increasing order by the new language's rules. If there are multiple solutions, return any of them.
//
// Constraints:
//
// - 1 <= words.length <= 100
// - 1 <= words[i].length <= 100
// - words[i] consists of only lowercase English letters.
package aliendictionary

const (
	minByte    byte = 'a'
	numLetters      = 'z' - minByte + 1
)

func alienOrder(words []string) string {
	// Approach: Derive letter-order edges from the first differing letter of adjacent words, then sort topologically with Kahn's algorithm.
	// graph representing directed edges, implying a letter comes before another
	g := [numLetters][numLetters]bool{}
	// all the letters in the language
	known := [numLetters]bool{}
	// keep track of the number of incoming edges for each node in the graph
	indegree := [numLetters]int{}
	// count unique letters
	count := 0

	var prev []byte
	for _, wordStr := range words {
		word := []byte(wordStr)

		// mark known letters
		for _, b := range word {
			if !known[b-minByte] {
				known[b-minByte] = true
				count++
			}
		}

		// compare with previous word
		for i, c1 := range prev {
			if i > len(word)-1 {
				break // previous word is larger
			}

			c1 -= minByte
			c2 := word[i] - minByte
			if c1 == c2 {
				continue // compare the next letter
			}

			// if c2 appears before c1, there is a contradiction
			if g[c2][c1] {
				return "" // no valid order exists
			}

			// we know that c1 comes before c2
			if !g[c1][c2] {
				g[c1][c2] = true
				indegree[c2]++ // increment degree of c2
			}

			break
		}

		prev = word
	}

	// perform a topological sort using a queue
	queue := []int{}

	// start with all characters of zero degree,
	// meaning they could appear at the beginning of the order
	for c, degree := range indegree {
		if known[c] && degree == 0 {
			queue = append(queue, c)
		}
	}

	// we continuously pop elements from the queue until empty
	var res []byte
	for len(queue) > 0 {
		// pop element from the queue
		el := queue[0]
		queue = queue[1:]

		// add element to the answer
		res = append(res, byte(el)+minByte)

		// reduce indegree of connected nodes by 1
		for n, connected := range g[el] {
			if !connected {
				continue
			}

			indegree[n]--

			if indegree[n] == 0 {
				// node could come next in the order
				queue = append(queue, n)
			}
		}
	}

	// check if the length of the answer matches the count of unique letters
	if len(res) > 0 && len(res) != count {
		return "" // cycle or other issue
	}

	return string(res)
}
