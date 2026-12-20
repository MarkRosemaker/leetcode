// Package theskylineproblem is LeetCode problem 218, The Skyline Problem.
//
// Return the skyline formed by a set of buildings as a list of key points.
//
// https://leetcode.com/problems/the-skyline-problem/
//
// A city's skyline is the outer contour of the silhouette formed by all the buildings in that city when viewed from a distance. Given the locations and heights of all the buildings, return the skyline formed by these buildings collectively.
//
// The geometric information of each building is given in the array buildings where buildings[i] = [left_i, right_i, height_i]:
//
// - left_i is the x coordinate of the left edge of the i^th building.
// - right_i is the x coordinate of the right edge of the i^th building.
// - height_i is the height of the i^th building.
//
// You may assume all buildings are perfect rectangles grounded on an absolutely flat surface at height 0.
//
// The skyline should be represented as a list of "key points" sorted by their x-coordinate in the form [[x_1,y_1],[x_2,y_2],...]. Each key point is the left endpoint of some horizontal segment in the skyline except the last point in the list, which always has a y-coordinate 0 and is used to mark the skyline's termination where the rightmost building ends. Any ground between the leftmost and rightmost buildings should be part of the skyline's contour.
//
// Note: There must be no consecutive horizontal lines of equal height in the output skyline. For instance, [...,[2 3],[4 5],[7 5],[11 5],[12 7],...] is not acceptable; the three lines of height 5 should be merged into one in the final output as such: [...,[2 3],[4 5],[12 7],...]
//
// Constraints:
//
// - 1 <= buildings.length <= 10^4
// - 0 <= left_i < right_i <= 2^31 - 1
// - 1 <= height_i <= 2^31 - 1
// - buildings is sorted by left_i in non-decreasing order.
package theskylineproblem

import (
	"container/heap"
	"sort"
)

func getSkyline(bs [][]int) [][]int {
	// Approach: Sweep building edges sorted by x with an indexed max-heap of standing heights, recording the height wherever the tallest changes.
	points := make([]*Point, len(bs)*2)
	lefts := make([]*Point, len(bs))
	for i, b := range bs {
		left := &Point{idx: -1, buildingID: i, isLeft: true, x: b[0], y: b[2]}
		lefts[i] = left

		points[2*i] = left
		points[2*i+1] = &Point{idx: -1, buildingID: i, x: b[1], y: b[2]}
	}

	sort.Slice(points, func(i, j int) bool {
		switch {
		case points[i].x != points[j].x:
			return points[i].x < points[j].x // sort by x first
		case points[i].isLeft == points[j].isLeft:
			// same x and same type
			return points[i].y > points[j].y // from highest to lowest
		default:
			// first the left side of a building
			return points[i].isLeft
		}
	})

	heights := &Heights{}
	yValues := map[int]int{}
	for _, p := range points {
		if p.isLeft {
			// update the height at point x
			if heights.Len() == 0 || p.y > (*heights)[0].y {
				yValues[p.x] = max(yValues[p.x], p.y)
			}

			heap.Push(heights, p)

			continue
		}

		prevY := heights.Y()

		// we can remove the left equivalent of this point
		heap.Remove(heights, lefts[p.buildingID].idx)

		if heights.Len() == 0 {
			yValues[p.x] = 0
			continue
		}

		curY := heights.Y() // after removing
		if prevY == curY {
			continue // nothing more to do
		}

		// update the height at this x
		if oldY, ok := yValues[p.x]; !ok {
			yValues[p.x] = curY
		} else {
			yValues[p.x] = min(oldY, curY)
		}
	}

	res := [][]int{}
	for x, y := range yValues {
		res = append(res, []int{x, y})
	}

	sort.Slice(res, func(i, j int) bool { return res[i][0] < res[j][0] })

	return res
}

// Point is the left or right edge of a building, where the skyline may change.
type Point struct {
	idx        int
	buildingID int
	isLeft     bool
	y          int
	x          int
}

// Heights is a max-heap of the edges of the standing buildings, by height.
type Heights []*Point

// Y is the height of the tallest standing building.
func (h Heights) Y() int { return h[0].y }

// Len implements heap.Interface.
func (h Heights) Len() int { return len(h) }

// Less implements heap.Interface.
func (h Heights) Less(i, j int) bool { return h[i].y > h[j].y }

// Swap implements heap.Interface.
func (h Heights) Swap(i, j int) {
	h[i].idx = j
	h[j].idx = i
	h[i], h[j] = h[j], h[i]
}

// Push implements heap.Interface.
func (h *Heights) Push(x any) {
	p := x.(*Point)
	p.idx = len(*h)
	*h = append(*h, p)
}

// Pop implements heap.Interface.
func (h *Heights) Pop() any {
	v := (*h)[len(*h)-1]
	*h = (*h)[:len(*h)-1]
	return v
}
