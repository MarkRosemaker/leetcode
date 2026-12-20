// Package fractionadditionandsubtraction is LeetCode problem 592, Fraction Addition and Subtraction.
//
// Evaluate an expression of fraction additions and subtractions as an irreducible fraction.
//
// https://leetcode.com/problems/fraction-addition-and-subtraction/
//
// Given a string expression representing an expression of fraction addition and subtraction, return the calculation result in string format.
//
// The final result should be an irreducible fraction (https://en.wikipedia.org/wiki/Irreducible_fraction). If your final result is an integer, change it to the format of a fraction that has a denominator 1. So in this case, 2 should be converted to 2/1.
//
// Constraints:
//
// - The input string only contains '0' to '9', '/', '+' and '-'. So does the output.
// - Each fraction (input and output) has the format ±numerator/denominator. If the first input fraction or the output is positive, then '+' will be omitted.
// - The input only contains valid irreducible fractions, where the numerator and denominator of each fraction will always be in the range [1, 10]. If the denominator is 1, it means this fraction is actually an integer in a fraction format defined above.
// - The number of given fractions will be in the range [1, 10].
// - The numerator and denominator of the final result are guaranteed to be valid and in the range of 32-bit int.
package fractionadditionandsubtraction

import "fmt"

type fraction = [2]int

const (
	numerator   = 0
	denominator = 1
)

func fractionAddition(expression string) string {
	// Approach: Parse fractions left to right, adding each to the running result over a common denominator and reducing with the gcd.
	// Initialize result
	res := fraction{0, 1}

	// Initialize first fraction
	cur := fraction{}
	neg := false
	part := numerator

	for _, r := range expression {
		switch r {
		case '/':
			// Since we have a numerator, set the sign
			if neg {
				cur[numerator] *= -1
			}

			// Switch to denominator
			part = denominator
		case '+', '-': // We are parsing a new fraction
			// Add the previous fraction
			res = add(res, cur)

			// Initialize the next fraction
			cur = fraction{}
			neg = r == '-'
			part = numerator
		default: // '0' to '9'
			// Add the number to the respective part of the fraction
			cur[part] = cur[part]*10 + int(r-'0')
		}
	}

	// Add the last fraction and cancel
	res = cancel(add(res, cur))

	return fmt.Sprintf("%d/%d", res[0], res[1])
}

// add adds two fractions and returns the result.
func add(a, b fraction) fraction {
	// If the a is zero, just return b
	if a[numerator] == 0 {
		return b
	}

	// If the fractions have the same denominator, just add the numerators
	if a[denominator] == b[denominator] {
		return fraction{a[numerator] + b[numerator], a[denominator]}
	}

	// Add the two numbers
	return cancel(fraction{
		a[numerator]*b[denominator] + b[numerator]*a[denominator],
		a[denominator] * b[denominator],
	})
}

func abs(x int) int {
	if x < 0 {
		return -x
	}

	return x
}

// cancel reduces the fraction to its irreducible form by dividing both the numerator and denominator by their greatest common divisor (gcd).
// If the numerator is zero, it returns 0/1.
func cancel(frac fraction) fraction {
	if frac[numerator] == 0 {
		return fraction{0, 1}
	}

	divisor := gcd(abs(frac[numerator]), frac[denominator])
	if divisor == 1 {
		return frac
	}

	frac[numerator] /= divisor
	frac[denominator] /= divisor

	return frac
}

// gcd calculates the greatest common divisor of two integers using the Euclidean algorithm.
func gcd(a, b int) int {
	if b == 0 {
		return a
	}

	if a > b {
		return gcd(b, a%b)
	}

	return gcd(a, b%a)
}
