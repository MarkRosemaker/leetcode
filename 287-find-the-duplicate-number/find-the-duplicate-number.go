// Package findtheduplicatenumber is LeetCode problem 287, Find the Duplicate Number.
//
// Find the one repeated number in an array of n + 1 integers in [1, n], without modifying it and in constant space.
//
// https://leetcode.com/problems/find-the-duplicate-number/
//
// Given an array of integers nums containing n + 1 integers where each integer is in the range [1, n] inclusive.
//
// There is only one repeated number in nums, return this repeated number.
//
// You must solve the problem without modifying the array nums and using only constant extra space.
//
// Constraints:
//
// - 1 <= n <= 10^5
// - nums.length == n + 1
// - 1 <= nums[i] <= n
// - All the integers in nums appear only once except for precisely one integer which appears two or more times.
//
// Follow up:
//
// - How can we prove that at least one duplicate number must exist in nums?
// - Can you solve the problem in linear runtime complexity?
package findtheduplicatenumber

func findDuplicate(nums []int) int {
	// Approach: Treat values as next pointers and use Floyd's fast and slow pointers to find the cycle's entrance, which is the duplicate.
	// NOTE: You must solve the problem without modifying the array nums and using only constant extra space.

	// Solution 1:

	// There's a cycle in the linked list:
	// indices:    0  1  2  3  4
	// example 1: [3, 1, 3, 4, 2] -> two cycles: [3 4 2 _3_] [1]
	// example 2: [1, 3, 4, 2, 2] -> [1 3 2 4 _2_]

	// Using the fast-slow pointers technique, we traverse the linked list.
	fast := nums[0]
	slow := nums[0]
	for {
		// The slow pointer moves one step at a time while the fast pointer moves two steps at a time.
		slow = nums[slow]
		fast = nums[nums[fast]]

		// If there's a cycle in the linked list (indicating a duplicate number), the fast and slow pointers will eventually meet.
		if fast == slow {
			break
		}
	}

	// After identifying the meeting point, we reset the slow pointer to the start and move both pointers at the same pace until they meet again. The meeting point will be the duplicate number.
	slow = nums[0]
	for slow != fast {
		slow = nums[slow]
		fast = nums[fast]
	}

	return slow

	// // Solution 2:

	// // Since the numbers in the array are in the range [1, n] and there's only one repeated number, we can use binary search to find the duplicate number.
	// // We perform binary search on the range [1, n], and for each mid value, we count the number of elements in the array that are less than or equal to the mid value.
	// left, right := 1, len(nums)-1
	// for left < right {
	// 	mid := left + (right-left)/2

	// 	// Count the numbers less than or equal to mid
	// 	count := 0
	// 	for _, n := range nums {
	// 		if n <= mid {
	// 			count++
	// 		}
	// 	}

	// 	// If the count is greater than mid, then the duplicate lies in the left half of the range; otherwise, it lies in the right half.
	// 	if count > mid {
	// 		right = mid
	// 	} else {
	// 		left = mid + 1
	// 	}
	// }

	// return left
}
