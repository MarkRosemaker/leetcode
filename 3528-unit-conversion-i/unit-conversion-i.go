// Package unitconversioni is LeetCode problem 3528, Unit Conversion I.
//
// Return how many units of each type equal one unit of type 0, modulo 10^9 + 7.
//
// https://leetcode.com/problems/unit-conversion-i/
//
// There are n types of units indexed from 0 to n - 1. You are given a 2D integer array conversions of length n - 1, where conversions[i] = [sourceUnit_i, targetUnit_i, conversionFactor_i]. This indicates that a single unit of type sourceUnit_i is equivalent to conversionFactor_i units of type targetUnit_i.
//
// Return an array baseUnitConversion of length n, where baseUnitConversion[i] is the number of units of type i equivalent to a single unit of type 0. Since the answer may be large, return each baseUnitConversion[i] modulo 10^9 + 7.
//
// Constraints:
//
// - 2 <= n <= 10^5
// - conversions.length == n - 1
// - 0 <= sourceUnit_i, targetUnit_i < n
// - 1 <= conversionFactor_i <= 10^9
// - It is guaranteed that unit 0 can be converted into any other unit through a unique combination of conversions without using any conversions in the opposite direction.
package unitconversioni

const (
	divisor                                  = 1e9 + 7
	sourceUnit, targetUnit, conversionFactor = 0, 1, 2
)

func baseUnitConversions(conversions [][]int) []int {
	// Approach: Process conversions in order, deferring those whose source unit is not yet known until that unit's factor is computed.
	n := len(conversions) + 1

	// baseUnitConv[i] is the number of units of type i equivalent to a single unit of type 0. Since the answer may be large, return each baseUnitConv[i] modulo 10^9 + 7.
	baseUnitConv := make([]int, n)
	baseUnitConv[0] = 1 // same unit type

	need := make(map[int][][]int)
	for _, conv := range conversions {
		// we don't have the value of the source unit yet, so remember this conversion
		src := conv[sourceUnit]
		if baseUnitConv[src] == 0 {
			need[src] = append(need[src], conv)
			continue
		}

		// calculate the base unit conversion
		baseUnitConv[conv[targetUnit]] = (conv[conversionFactor] * baseUnitConv[src]) % divisor

		// now we have the result for the target unit and can do the calculation
		for _, prev := range need[conv[targetUnit]] {
			baseUnitConv[prev[targetUnit]] = (prev[conversionFactor] * baseUnitConv[conv[targetUnit]]) % divisor
		}

		delete(need, conv[targetUnit])
	}

	// NOTE: if need were not empty, the guarantee would have been violated

	return baseUnitConv
}
