// Package mostprofitassigningwork is LeetCode problem 826, Most Profit Assigning Work.
//
// Return the maximum total profit from assigning each worker at most one job they are able to do.
//
// https://leetcode.com/problems/most-profit-assigning-work/
//
// You have n jobs and m workers. You are given three arrays: difficulty, profit, and worker where:
//
// - difficulty[i] and profit[i] are the difficulty and the profit of the i^th job, and
// - worker[j] is the ability of j^th worker (i.e., the j^th worker can only complete a job with difficulty at most worker[j]).
//
// Every worker can be assigned at most one job, but one job can be completed multiple times.
//
// - For example, if three workers attempt the same job that pays $1, then the total profit will be $3. If a worker cannot complete any job, their profit is $0.
//
// Return the maximum profit we can achieve after assigning the workers to the jobs.
//
// Constraints:
//
// - n == difficulty.length
// - n == profit.length
// - m == worker.length
// - 1 <= n, m <= 10^4
// - 1 <= difficulty[i], profit[i], worker[i] <= 10^5
package mostprofitassigningwork

import (
	"slices"
)

func maxProfitAssignment(difficulty, profit, worker []int) int {
	// Approach: Sort jobs by profit and workers by ability, both descending, and advance one pointer past jobs too hard for each worker.
	n := len(difficulty) // == len(profit)

	// Sort the jobs by profit in descending order and workers by ability in descending order
	jobs := make([]Job, n)
	for i := range n {
		jobs[i] = Job{difficulty: difficulty[i], profit: profit[i]}
	}

	slices.SortFunc(jobs, func(a, b Job) int { return b.profit - a.profit })
	slices.SortFunc(worker, func(a, b int) int { return b - a })

	// Iterate through the workers and assign them the most profitable job they can do
	total := 0
	i := 0 // Index for jobs
	for _, ability := range worker {
		// Skip jobs that are too difficult for the current worker
		for ; i < n && jobs[i].difficulty > ability; i++ {
		}

		if i == n {
			// No more jobs available that the workers can do
			return total
		}

		// We found the most profitable, doable job
		total += jobs[i].profit
	}

	return total
}

// Job is a job's difficulty and profit.
type Job struct {
	difficulty int
	profit     int
}
