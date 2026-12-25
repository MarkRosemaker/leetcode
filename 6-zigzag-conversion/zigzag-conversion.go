// Package zigzagconversion is LeetCode problem 6, Zigzag Conversion.
//
// Write a string in a zigzag pattern on a number of rows and read it line by line.
//
// https://leetcode.com/problems/zigzag-conversion/
//
// The string "PAYPALISHIRING" is written in a zigzag pattern on a given number of rows like this: (you may want to display this pattern in a fixed font for better legibility)
//
//	P   A   H   N
//	A P L S I I G
//	Y   I   R
//
// And then read line by line: "PAHNAPLSIIGYIR"
//
// Write the code that will take a string and make this conversion given a number of rows:
//
//	string convert(string s, int numRows);
//
// Constraints:
//
// - 1 <= s.length <= 1000
// - s consists of English letters (lower-case and upper-case), ',' and '.'.
// - 1 <= numRows <= 1000
//
//nolint:dupword // the zigzag has I twice in a row
package zigzagconversion

func convert(s string, numRows int) string {
	// Approach: Jump directly to each row's characters using the cycle length, alternating vertical and diagonal steps for middle rows.
	if numRows == 1 {
		return s
	}

	sLen := len(s)
	res := make([]byte, sLen)
	writeIndex := 0

	maxHop := (numRows - 1) * 2
	for row := range numRows {
		vertical := true
		for j := row; j < sLen; {
			res[writeIndex] = s[j]
			writeIndex++

			if vertical {
				if (row != 0) && (row != numRows-1) {
					// if row has diagonals (i.e. not first / last), increment to diagonal
					j += maxHop - 2*row
					vertical = false
				} else {
					// increment to next vertical
					j += maxHop
				}
			} else { // is diagnoal
				// increment to next vertical
				j += 2 * row
				vertical = true
			}
		}
	}

	return string(res)
}

func convert2(s string, numRows int) string {
	if numRows == 1 {
		return s // can't go up and down
	}

	matrix := make([][]byte, numRows)

	down := true
	row := 0
	for _, b := range []byte(s) {
		matrix[row] = append(matrix[row], b)

		// decide if we switch direction
		switch row {
		case numRows - 1:
			down = false
		case 0:
			down = true
		}

		if down {
			row++ // go down
		} else {
			// go up (and to the right but that doesn't matter for the result)
			row--
		}
	}

	res := []byte{}
	for _, row := range matrix {
		res = append(res, row...)
	}

	return string(res)
}
