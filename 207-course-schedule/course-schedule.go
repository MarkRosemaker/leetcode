// Package courseschedule is LeetCode problem 207, Course Schedule.
//
// Return true if you can finish all courses given the prerequisites, otherwise return false.
//
// https://leetcode.com/problems/course-schedule/
//
// There are a total of numCourses courses you have to take, labeled from 0 to numCourses - 1. You are given an array prerequisites where prerequisites[i] = [a_i, b_i] indicates that you must take course b_i first if you want to take course a_i.
//
// - For example, the pair [0, 1], indicates that to take course 0 you have to first take course 1.
//
// Return true if you can finish all courses. Otherwise, return false.
//
// Constraints:
//
// - 1 <= numCourses <= 2000
// - 0 <= prerequisites.length <= 5000
// - prerequisites[i].length == 2
// - 0 <= a_i, b_i < numCourses
// - All the pairs prerequisites[i] are unique.
package courseschedule

func canFinish(numCourses int, prerequisites [][]int) bool {
	// Approach: Use depth-first search (DFS) to detect cycles in the course dependency graph to determine if all courses can be finished.
	// collect lists of all requirements
	reqs := make([][]int, numCourses)
	for _, prereq := range prerequisites {
		reqs[prereq[0]] = append(reqs[prereq[0]], prereq[1])
	}

	visiting := map[int]bool{}

	var dfs func(course int) bool

	dfs = func(course int) bool {
		if len(reqs[course]) == 0 {
			return true // we already took the course
		}

		if visiting[course] {
			return false // we've seen the course before, indicating there is a loop
		}

		visiting[course] = true

		// try to take all required courses
		for _, req := range reqs[course] {
			if !dfs(req) {
				return false
			}
		}

		delete(visiting, course)

		reqs[course] = nil // mark course as taken

		return true
	}

	for course := range numCourses {
		if !dfs(course) {
			return false
		}
	}

	return true
}
