package sort

func quickSort(arr []int) { quickSortHelper(arr, 0, len(arr)-1) }

func quickSortHelper(arr []int, left, right int) {
	if left >= right {
		return
	}

	pivot := arr[(left+right)/2]
	index := partition(arr, left, right, pivot)
	quickSortHelper(arr, left, index-1)
	quickSortHelper(arr, index, right)
}

func partition(arr []int, left, right, pivot int) int {
	for left <= right {
		// Move the left pointer to the right until we find an element greater than or equal to the pivot
		for arr[left] < pivot {
			left++
		}

		// Move the right pointer to the left until we find an element less than or equal to the pivot
		for arr[right] > pivot {
			right--
		}

		if left <= right {
			arr[left], arr[right] = arr[right], arr[left] // swap

			// Move the pointers
			left++
			right--
		}
	}

	// Return the index of the first element greater than the pivot
	return left
}
