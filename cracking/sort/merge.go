package sort

func mergeSort(arr []int) { mergeSortHelper(arr, make([]int, len(arr)), 0, len(arr)-1) }

func mergeSortHelper(arr, tmp []int, leftStart, rightEnd int) {
	if leftStart >= rightEnd {
		return
	}

	mid := (leftStart + rightEnd) / 2
	mergeSortHelper(arr, tmp, leftStart, mid)
	mergeSortHelper(arr, tmp, mid+1, rightEnd)
	mergeHalves(arr, tmp, leftStart, mid, rightEnd)
}

func mergeHalves(arr, tmp []int, leftStart, mid, rightEnd int) {
	left, right := leftStart, mid+1
	idx := leftStart

	// Merge elements from both halves into the temporary array
	for left <= mid && right <= rightEnd {
		if arr[left] <= arr[right] {
			tmp[idx] = arr[left]
			left++
		} else {
			tmp[idx] = arr[right]
			right++
		}

		idx++
	}

	// Copy any remaining elements from the left half
	copy(tmp[idx:], arr[left:mid+1])

	// Copy any remaining elements from the right half
	copy(tmp[idx:], arr[right:rightEnd+1])

	// Copy the sorted elements back into the original array
	copy(arr[leftStart:rightEnd+1], tmp[leftStart:rightEnd+1])
}
