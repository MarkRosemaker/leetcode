// Package integertoroman is LeetCode problem 12, Integer to Roman.
//
// Convert an integer to a Roman numeral.
//
// https://leetcode.com/problems/integer-to-roman/
//
// Seven different symbols represent Roman numerals with the following values:
//
// | Symbol | Value |
// | --- | --- |
// | I | 1 |
// | V | 5 |
// | X | 10 |
// | L | 50 |
// | C | 100 |
// | D | 500 |
// | M | 1000 |
//
// Roman numerals are formed by appending the conversions of decimal place values from highest to lowest. Converting a decimal place value into a Roman numeral has the following rules:
//
// - If the value does not start with 4 or 9, select the symbol of the maximal value that can be subtracted from the input, append that symbol to the result, subtract its value, and convert the remainder to a Roman numeral.
// - If the value starts with 4 or 9 use the subtractive form representing one symbol subtracted from the following symbol, for example, 4 is 1 (I) less than 5 (V): IV and 9 is 1 (I) less than 10 (X): IX. Only the following subtractive forms are used: 4 (IV), 9 (IX), 40 (XL), 90 (XC), 400 (CD) and 900 (CM).
// - Only powers of 10 (I, X, C, M) can be appended consecutively at most 3 times to represent multiples of 10. You cannot append 5 (V), 50 (L), or 500 (D) multiple times. If you need to append a symbol 4 times use the subtractive form.
//
// Given an integer, convert it to a Roman numeral.
//
// Constraints:
//
// - 1 <= num <= 3999
package integertoroman

func intToRoman(num int) string {
	// Approach: Greedily emit symbols from largest to smallest, prefixing the subtractive letter when the remainder falls just short of a value.
	res := []byte{}

	process := func(val int, letter byte, sub int, pre byte) {
		for val <= num+sub {
			if num < val {
				// prefix the letter to subtract
				res = append(res, pre)
				num += sub
			}

			res = append(res, letter)
			num -= val
		}
	}

	// `C` can be placed before `D` (500) and `M` (1000) to make 400 and 900.
	process(1000, 'M', 100, 'C')
	process(500, 'D', 100, 'C')

	// `X` can be placed before `L` (50) and `C` (100) to make 40 and 90.
	process(100, 'C', 10, 'X')
	process(50, 'L', 10, 'X')

	// `I` can be placed before `V` (5) and `X` (10) to make 4 and 9.
	process(10, 'X', 1, 'I')
	process(5, 'V', 1, 'I')

	process(1, 'I', 0, 0)

	return string(res)
}

var (
	valueMap = []int{1000, 900, 500, 400, 100, 90, 50, 40, 10, 9, 5, 4, 1}
	valueKey = []string{"M", "CM", "D", "CD", "C", "XC", "L", "XL", "X", "IX", "V", "IV", "I"}
)

func intToRoman2(num int) string {
	res := []byte{}

	for i, val := range valueMap {
		for val <= num {
			res = append(res, valueKey[i]...)
			num -= val
		}
	}

	return string(res)
}
