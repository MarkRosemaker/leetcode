// Package pathcrossing is LeetCode problem 1496, Path Crossing.
//
// Determine if a path of unit moves north, south, east and west visits any point twice.
//
// https://leetcode.com/problems/path-crossing/
//
// Given a string path, where path[i] = 'N', 'S', 'E' or 'W', each representing moving one unit north, south, east, or west, respectively. You start at the origin (0, 0) on a 2D plane and walk on the path specified by path.
//
// Return true if the path crosses itself at any point, that is, if at any time you are on a location you have previously visited. Return false otherwise.
//
// Constraints:
//
// - 1 <= path.length <= 10^4
// - path[i] is either 'N', 'S', 'E', or 'W'.
package pathcrossing

// Point is a point on the path, as x and y.
type Point [2]int

var visitedMark = struct{}{}

const xIdx, yIdx = 0, 1

func isPathCrossing(path string) bool {
	// Approach: Walk the path, recording visited points in a hash set, and report a crossing when a point repeats.
	origin := Point{0, 0}
	visited := map[Point]struct{}{origin: visitedMark}

	cur := origin
	for _, r := range path {
		switch r {
		case 'N':
			cur[yIdx]++
		case 'S':
			cur[yIdx]--
		case 'E':
			cur[xIdx]++
		case 'W':
			cur[xIdx]--
		}

		if _, alreadyVisited := visited[cur]; alreadyVisited {
			return true
		}

		visited[cur] = visitedMark
	}

	return false
}
