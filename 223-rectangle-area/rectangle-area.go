// Package rectanglearea is LeetCode problem 223, Rectangle Area.
//
// Return the total area covered by two rectilinear rectangles.
//
// https://leetcode.com/problems/rectangle-area/
//
// Given the coordinates of two rectilinear rectangles in a 2D plane, return the total area covered by the two rectangles.
//
// The first rectangle is defined by its bottom-left corner (ax1, ay1) and its top-right corner (ax2, ay2).
//
// The second rectangle is defined by its bottom-left corner (bx1, by1) and its top-right corner (bx2, by2).
//
// Constraints:
//
// - -10^4 <= ax1 <= ax2 <= 10^4
// - -10^4 <= ay1 <= ay2 <= 10^4
// - -10^4 <= bx1 <= bx2 <= 10^4
// - -10^4 <= by1 <= by2 <= 10^4
package rectanglearea

func computeArea(
	ax1, ay1, ax2, ay2,
	bx1, by1, bx2, by2 int,
) int {
	// Approach: Add both rectangle areas and subtract the overlap, clamping its width and height at zero.
	return (ax2-ax1)*(ay2-ay1) + // area of first rectangle
		(bx2-bx1)*(by2-by1) - // area of second rectangle
		// overlap
		max(min(ax2, bx2)-max(ax1, bx1), 0)*
			max(min(ay2, by2)-max(ay1, by1), 0)
}
