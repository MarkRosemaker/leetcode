// Package minimumoperationstotransformarrayintoalternatingprime is LeetCode problem 3896, Minimum Operations to Transform Array into Alternating Prime.
//
// Return the minimum number of increments to make even indices prime and odd indices non-prime.
//
// https://leetcode.com/problems/minimum-operations-to-transform-array-into-alternating-prime/
//
// You are given an integer array nums.
//
// An array is considered alternating prime if:
//
// - Elements at even indices (0-based) are prime numbers.
// - Elements at odd indices are non-prime numbers.
//
// In one operation, you may increment any element by 1.
//
// Return the minimum number of operations required to transform nums into an alternating prime array.
//
// A prime number is a natural number greater than 1 with only two factors, 1 and itself.
//
// Constraints:
//
// - 1 <= nums.length <= 10^5
// - 1 <= nums[i] <= 10^5
package minimumoperationstotransformarrayintoalternatingprime

import (
	"math"
	"sort"
)

// Global slice holding all primes up to maxLimit.
var primes []int

const maxLimit = 1.2e5

// init runs automatically before main, builds the prime slice using a sieve.
func init() {
	// Sieve of Eratosthenes
	isComposite := make([]bool, maxLimit+1)
	isComposite[0] = true
	isComposite[1] = true

	for p := 2; p*p <= maxLimit; p++ {
		if !isComposite[p] {
			for multiple := p * p; multiple <= maxLimit; multiple += p {
				isComposite[multiple] = true
			}
		}
	}

	// Collect primes into the global slice
	for i := 2; i <= maxLimit; i++ {
		if !isComposite[i] {
			primes = append(primes, i)
		}
	}
}

func minOperations(nums []int) int {
	// Approach: Sieve primes once, then raise even-index values to the next prime by binary search and bump odd-index primes by one or two.
	ops := 0
	for i, num := range nums {
		switch {
		case i%2 == 0:
			// should be prime
			ops += nextPrime(num) - num
		case num == 2:
			ops += 2
		case isPrime(num):
			ops++
		}
	}

	return ops
}

func isPrime(n int) bool {
	if n < 2 || n > maxLimit {
		return false
	}

	// Only need to check divisibility by primes up to sqrt(n)
	limit := int(math.Sqrt(float64(n)))
	for _, p := range primes {
		if p > limit {
			break
		}

		if n%p == 0 {
			return false
		}
	}

	return true
}

func nextPrime(n int) int {
	if n < 2 {
		return 2
	}

	// Binary search for first prime > n
	idx := sort.Search(len(primes), func(i int) bool {
		return primes[i] >= n
	})
	if idx == len(primes) {
		// No prime greater than n in the precomputed list
		return -1
	}

	return primes[idx]
}
