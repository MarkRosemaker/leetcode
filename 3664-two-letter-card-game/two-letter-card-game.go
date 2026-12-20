// Package twolettercardgame is LeetCode problem 3664, Two-Letter Card Game.
//
// Return the maximum number of pairs of cards containing x that differ in exactly one position.
//
// https://leetcode.com/problems/two-letter-card-game/
//
// You are given a deck of cards represented by a string array cards, and each card displays two lowercase letters.
//
// You are also given a letter x. You play a game with the following rules:
//
// - Start with 0 points.
// - On each turn, you must find two compatible cards from the deck that both contain the letter x in any position.
// - Remove the pair of cards and earn 1 point.
// - The game ends when you can no longer find a pair of compatible cards.
//
// Return the maximum number of points you can gain with optimal play.
//
// Two cards are compatible if the strings differ in exactly 1 position.
//
// Constraints:
//
// - 2 <= cards.length <= 10^5
// - cards[i].length == 2
// - Each cards[i] is composed of only lowercase English letters between 'a' and 'j'.
// - x is a lowercase English letter between 'a' and 'j'.
package twolettercardgame

import (
	"container/heap"
)

// Number of possible letters ('a' to 'j').
const numLetters int = 'j' - 'a' + 1

func score(cards []string, x byte) int {
	// freqXFirst: counts of cards with x in the first position and another letter in the second
	// freqXSecond: counts of cards with x in the second position and another letter in the first
	freqXFirst, freqXSecond := make([]int, numLetters), make([]int, numLetters)

	// Count of 'xx' cards (both letters are x)
	doubleXCount := 0

	// Count the cards by type
	for _, card := range cards {
		isXFirst, isXSecond := card[0] == x, card[1] == x
		switch {
		case isXFirst && isXSecond:
			// Both letters are x (e.g., "xx")
			doubleXCount++
		case isXFirst:
			// x in first position, count the second letter
			freqXFirst[card[1]-'a']++
		case isXSecond:
			// x in second position, count the first letter
			freqXSecond[card[0]-'a']++
		}
	}

	// summarize returns the total count and the max count for any letter (excluding x itself)
	summarize := func(freq []int, avoid int) (int, int) {
		total, maxCount := 0, 0
		for i, count := range freq {
			if i == avoid {
				continue // skip x itself
			}

			total += count
			if maxCount < count {
				maxCount = count
			}
		}

		return total, maxCount
	}

	// total cards with x in first position, max count for any second letter
	totalLeft, maxLeft := summarize(freqXFirst, int(x-'a'))
	// total cards with x in second position, max count for any first letter
	totalRight, maxRight := summarize(freqXSecond, int(x-'a'))

	// Start with the base number of pairs from both sides
	result := basePairs(totalLeft, maxLeft) + basePairs(totalRight, maxRight)

	// Try to use double-x cards to increase the score
	pairsLeft, pairsRight := 0, 0
	for range doubleXCount {
		gainLeft := delta(totalLeft, maxLeft, pairsLeft)
		gainRight := delta(totalRight, maxRight, pairsRight)

		if gainLeft == 0 && gainRight == 0 {
			// If neither side can gain, try to increment pairs if possible
			if pairsLeft < totalLeft {
				pairsLeft++
				continue
			}

			if pairsRight < totalRight {
				pairsRight++
				continue
			}

			break // No more gains possible
		}

		// Use the side with the greater gain
		if gainLeft >= gainRight {
			result += gainLeft
			pairsLeft++
		} else {
			result += gainRight
			pairsRight++
		}
	}

	return result
}

// basePairs computes the max number of pairs you can make from total cards, with no more than maxCount of any one type.
func basePairs(total, maxCount int) int {
	half := total / 2
	return min(half, total-maxCount)
}

// delta computes the gain from adding one more pair, given total cards, max of any type, and pairs already made.
func delta(total, maxCount, pairs int) int {
	if minPairs := max(2*maxCount-total, 0); pairs < minPairs {
		return 1
	}

	if pairs >= total {
		return 0
	}

	return (total + pairs) % 2
}

// Approach:
//   - Count all cards with x in the first or second position, and count 'xx' cards separately.
//   - For each side (x in first or second position), pair the most frequent non-x letters greedily.
//     Use an optimized greedy approach: if there are three or more positive frequencies, pair the two largest
//     down to the third's value in one step. If only two, pair as many as the second's frequency.
//   - After all pure pairs, pair any remaining singles with 'xx' cards (doubles).
//   - Finally, handle any leftover doubles and pure pairs that can be combined for extra points.
func score2(cards []string, x byte) int {
	// freqXFirst: counts of cards with x in the first position and another letter in the second
	// freqXSecond: counts of cards with x in the second position and another letter in the first
	freqXFirst, freqXSecond := make([]int, numLetters), make([]int, numLetters)

	// Count of 'xx' cards (both letters are x)
	doubleXCount := 0

	for _, card := range cards {
		isXFirst, isXSecond := card[0] == x, card[1] == x
		switch {
		case isXFirst && isXSecond:
			// Both letters are x (e.g., "xx")
			doubleXCount++
		case isXFirst:
			// x in first position, count the second letter
			freqXFirst[card[1]-'a']++
		case isXSecond:
			// x in second position, count the first letter
			freqXSecond[card[0]-'a']++
		}
	}

	// purePairs: number of pairs formed without using 'xx' cards
	// pairsWithDoubles: number of pairs formed by pairing leftovers with 'xx' cards
	purePairs, pairsWithDoubles := 0, 0
	for _, freq := range [][]int{freqXFirst, freqXSecond} {
		// Create a max-heap from the frequency counts
		h := MaxHeap{}
		for _, count := range freq {
			h.PushIntIfPositive(count)
		}

		for len(h) > 1 {
			// Get the two most frequent letters
			first, second := heap.Pop(&h).(int), heap.Pop(&h).(int)

			var canPair int
			if len(h) == 0 {
				// Only two positive frequencies: pair as many as the second's frequency
				canPair = second
			} else {
				// If three or more, pair the two largest down to the third's value in one step
				// Always pair at least once if possible
				canPair = max(min(first-h[0], second), 1)
			}

			// Pair the two most frequent letters and put back on the heap
			purePairs += canPair
			h.PushIntIfPositive(first - canPair)
			h.PushIntIfPositive(second - canPair)
		}

		// After all pure pairs, pair any remaining singles with 'xx' cards (doubles)
		for _, count := range h {
			canPair := min(count, doubleXCount)
			pairsWithDoubles += canPair
			doubleXCount -= canPair
		}
	}

	// Return total points: pairs with doubles, pure pairs, and any extra pairs from leftover doubles and pure pairs
	return pairsWithDoubles + purePairs +
		// The pure pairs could have been paired with doubles
		min(doubleXCount, purePairs)/2
}

// A MaxHeap is a max-heap of ints.
type MaxHeap []int

// Len implements heap.Interface.
func (h MaxHeap) Len() int { return len(h) }

// Less implements heap.Interface.
func (h MaxHeap) Less(i, j int) bool { return h[i] > h[j] }

// Swap implements heap.Interface.
func (h MaxHeap) Swap(i, j int) { h[i], h[j] = h[j], h[i] }

// Push implements heap.Interface.
func (h *MaxHeap) Push(x any) { *h = append(*h, x.(int)) }

// Pop implements heap.Interface.
func (h *MaxHeap) Pop() any {
	old := *h
	n := len(old)
	x := old[n-1]
	*h = old[0 : n-1]

	return x
}

// PushIntIfPositive pushes x if it is positive.
func (h *MaxHeap) PushIntIfPositive(x int) {
	if x > 0 {
		heap.Push(h, x)
	}
}
