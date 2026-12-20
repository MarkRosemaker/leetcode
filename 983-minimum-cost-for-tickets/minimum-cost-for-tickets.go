// Package minimumcostfortickets is LeetCode problem 983, Minimum Cost For Tickets.
//
// Return the minimum cost of 1-day, 7-day and 30-day passes covering every travel day.
//
// https://leetcode.com/problems/minimum-cost-for-tickets/
//
// You have planned some train traveling one year in advance. The days of the year in which you will travel are given as an integer array days. Each day is an integer from 1 to 365.
//
// Train tickets are sold in three different ways:
//
// - a 1-day pass is sold for costs[0] dollars,
// - a 7-day pass is sold for costs[1] dollars, and
// - a 30-day pass is sold for costs[2] dollars.
//
// The passes allow that many days of consecutive travel.
//
// - For example, if we get a 7-day pass on day 2, then we can travel for 7 days: 2, 3, 4, 5, 6, 7, and 8.
//
// Return the minimum number of dollars you need to travel every day in the given list of days.
//
// Constraints:
//
// - 1 <= days.length <= 365
// - 1 <= days[i] <= 365
// - days is in strictly increasing order.
// - costs.length == 3
// - 1 <= costs[i] <= 1000
package minimumcostfortickets

func mincostTickets(days, costs []int) int {
	// Approach: Fill a day-by-day DP of cumulative cost, taking the cheapest of a 1-, 7- or 30-day ticket ending on each travel day.
	// calculate the cumulative cost on each day until the last travel day
	costOnDay := make([]int, days[len(days)-1]+1)

	cost := 0
	for i, d := range days {
		// fill up the non-traveling days before
		if i > 0 { // if i==0, the cost is zero -- so as initialized
			firstNonTravelDay := days[i-1] + 1
			for j := range d - firstNonTravelDay {
				costOnDay[firstNonTravelDay+j] = cost
			}
		}

		costOnDay[d] = min(
			// yesterday's cost plus the cost of a single ticket
			costOnDay[d-1]+costs[0],
			// cost of seven days ago plus the cost of a seven day ticket
			costOnDay[max(d-7, 0)]+costs[1],
			// cost of thirty days ago plus the cost of a thirty day ticket
			costOnDay[max(d-30, 0)]+costs[2],
		)
		// NOTE: we need to use max to avoid invalid day index

		cost = costOnDay[d]
	}

	return cost
}
