// Package sort holds three sorts: bubble sort, merge sort and quicksort.
package sort

func bubble(arr []int) {
	isSorted := false
	lastUnsorted := len(arr) - 1

	// Loop until no swaps are made
	for !isSorted {
		isSorted = true

		for i := range lastUnsorted {
			if arr[i] > arr[i+1] {
				arr[i], arr[i+1] = arr[i+1], arr[i] // swap
				isSorted = false
			}
		}

		// Reduce the range of unsorted elements
		// because we know the last element is sorted
		lastUnsorted--
	}
}
