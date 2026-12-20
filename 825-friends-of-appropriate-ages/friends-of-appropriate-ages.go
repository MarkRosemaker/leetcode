// Package friendsofappropriateages is LeetCode problem 825, Friends Of Appropriate Ages.
//
// Return the total number of friend requests people send, given the age rules for sending one.
//
// https://leetcode.com/problems/friends-of-appropriate-ages/
//
// There are n persons on a social media website. You are given an integer array ages where ages[i] is the age of the i^th person.
//
// A Person x will not send a friend request to a person y (x != y) if any of the following conditions is true:
//
// - age[y] <= 0.5 * age[x] + 7
// - age[y] > age[x]
// - age[y] > 100 && age[x] < 100
//
// Otherwise, x will send a friend request to y.
//
// Note that if x sends a request to y, y will not necessarily send a request to x. Also, a person will not send a friend request to themself.
//
// Return the total number of friend requests made.
//
// Constraints:
//
// - n == ages.length
// - 1 <= n <= 2 * 10^4
// - 1 <= ages[i] <= 120
package friendsofappropriateages

const maxAge = 120

func numFriendRequests(ages []int) int {
	// Approach: Count people per age, and for each sender age add requests to every valid younger age plus pairs within the same age.
	counts := [maxAge + 1]int{}
	for _, age := range ages {
		counts[age]++
	}

	// The constraints for sending a friend request are:
	// - age[y] > 0.5 * age[x] + 7
	// - age[y] <= age[x]
	// - !(age[y] > 100 && age[x] < 100)
	//
	// The third constraint is redundant because if age[y] > age[x], the second constraint already fails.
	// Also, for age[x] < 15, age[y] <= 0.5*age[x] + 7, so no one under 15 can send requests.

	total := 0
	for ageX := 15; ageX <= maxAge; ageX++ {
		countX := counts[ageX]
		if countX == 0 {
			continue
		}

		// For each possible recipient ageY:
		// - ageY must be greater than 0.5*ageX + 7 (strictly)
		// - ageY must be less than or equal to ageX
		// So, iterate ageY from (ageX/2 + 8) up to ageX-1
		for ageY := ageX/2 + 8; ageY < ageX; ageY++ {
			total += countX * counts[ageY]
		}

		// People of the same age can send requests to each other (but not to themselves)
		// For countX people, each can send to (countX - 1) others of the same age
		total += countX * (countX - 1)
	}

	return total
}
