// Package powxn is LeetCode problem 50, Pow(x, n).
//
// Calculate x raised to the power n.
//
// https://leetcode.com/problems/powx-n/
//
// Implement pow(x, n) (http://www.cplusplus.com/reference/valarray/pow/), which calculates x raised to the power n (i.e., x^n).
//
// Constraints:
//
// - -100.0 < x < 100.0
// - -2^31 <= n <= 2^31-1
// - n is an integer.
// - Either x is not zero or n > 0.
// - -10^4 <= x^n <= 10^4
package powxn

func myPow(x float64, n int) float64 {
	// Approach: Use binary exponentiation, squaring the base when the exponent is even and multiplying it into the result when odd.
	if n == 0 {
		return 1
	}

	// Handle negative powers by converting to positive and taking reciprocal at the end
	neg := n < 0
	if neg {
		n *= -1
	}

	// Result is initialized to 1.0, as x^0 = 1
	res := 1.0
	for n > 0 {
		if n%2 == 0 {
			// If n is even, we can use the property:
			// x^n == x^(2*n/2) == (x*x)^(n/2)
			n /= 2
			x *= x
		} else {
			// If n is odd, we can use the property:
			// x^n == x^(n-1) * x
			// This means we can reduce n by 1 and multiply the result by x:
			n -= 1
			res *= x
		}
	}

	if neg {
		// If the original n was negative, we return the reciprocal of the result
		return 1 / res
	}

	return res
}
