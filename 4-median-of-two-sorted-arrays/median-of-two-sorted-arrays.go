// Package medianoftwosortedarrays is LeetCode problem 4, Median of Two Sorted Arrays.
//
// Return the median of two sorted arrays in O(log (m+n)) time.
//
// https://leetcode.com/problems/median-of-two-sorted-arrays/
//
// Given two sorted arrays nums1 and nums2 of size m and n respectively, return the median of the two sorted arrays.
//
// The overall run time complexity should be O(log (m+n)).
//
// Constraints:
//
// - nums1.length == m
// - nums2.length == n
// - 0 <= m <= 1000
// - 0 <= n <= 1000
// - 1 <= m + n <= 2000
// - -10^6 <= nums1[i], nums2[i] <= 10^6
package medianoftwosortedarrays

func findMedianSortedArrays(nums1, nums2 []int) float64 {
	// Approach: Use two pointers per array to discard the overall smallest and largest element in pairs until the middle one or two remain.
	l1, l2, r1, r2 := 0, 0, len(nums1)-1, len(nums2)-1

	for {
		len2 := r2 - l2 + 1
		switch len1 := r1 - l1 + 1; len1 {
		case 0: // no more elements from nums1
			switch len2 {
			case 1:
				// return only element from nums2
				return float64(nums2[l2])
			case 2:
				// return average of the two element from nums2
				return float64(nums2[l2]+nums2[l2+1]) / 2
			}

			l2++
			r2--

			continue
		case 1:
			switch len2 {
			case 0: // no more elements from nums2
				// return only element from nums1
				return float64(nums1[l1])
			case 1:
				// one element in each slice, return their average
				return float64(nums1[l1]+nums2[l2]) / 2
			}
		case 2:
			if len2 == 0 {
				// no more elements in num2, return average of the two elements in nums1
				return float64(nums1[l1]+nums1[l1+1]) / 2
			}
		}

		if len2 == 0 {
			l1++
			r1--
			continue
		}

		if nums1[l1] < nums2[l2] {
			l1++
		} else {
			l2++
		}

		if nums1[r1] < nums2[r2] {
			r2--
		} else {
			r1--
		}
	}
}
