// Package sequentialdigits is LeetCode problem 1291, Sequential Digits.
//
// Return all integers in [low, high] whose digits each are one more than the previous.
//
// https://leetcode.com/problems/sequential-digits/
//
// An integer has sequential digits if and only if each digit in the number is one more than the previous digit.
//
// Return a sorted list of all the integers in the range [low, high] inclusive that have sequential digits.
//
// Constraints:
//
// - 10 <= low <= high <= 10^9
package sequentialdigits

import (
	"strconv"
)

const (
	maxHigh = 123456789
)

func sequentialDigits(low, high int) []int {
	// Approach: Adjust the digits of low up to the first sequential number, then step to each next sequential number until it exceeds high.
	if high > maxHigh {
		high = maxHigh
	}

	// create an array with all the numbers
	var digits []int
	for _, c := range strconv.Itoa(low) {
		digits = append(digits, int(c-'0'))
	}

	numDigits := len(digits)

	// create a function that makes the digits sequential
	nextSequential := func() {
		digits[0]++

		if first := digits[0]; first+numDigits <= 10 {
			// set each digit according to the first digit
			for i := range numDigits - 1 {
				digits[i+1] = first + i + 1
			}
		} else {
			// add a digit
			for i := range numDigits {
				digits[i] = i + 1
			}

			numDigits++
			digits = append(digits, numDigits)
		}
	}

	if first := digits[0]; first+numDigits > 10 {
		nextSequential()
	} else {
		for i := 1; i < numDigits; i++ {
			switch want := first + i; {
			case digits[i] == want:
				continue
			case digits[i] > want:
				nextSequential()
			default:
				// change the rest of the digits
				for range numDigits - i {
					digits[i] = first + i
					i++
				}
			}

			break
		}
	}

	var res []int
	for num := digitsToNum(digits); num <= high; num = digitsToNum(digits) {
		res = append(res, num)

		nextSequential() // construct the next sequential digits
	}

	return res
}

func digitsToNum(digits []int) int {
	num := 0
	for _, v := range digits {
		num *= 10
		num += v
	}

	return num
}
