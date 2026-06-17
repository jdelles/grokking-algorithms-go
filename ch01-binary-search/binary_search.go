package binarysearch

func binarySearch(list []int, target int) (int, bool) {
	low := 0
	high := len(list) - 1
	for low <= high {
		mid := low + (high-low)/2
		if list[mid] == target {
			return mid, true
		}
		if list[mid] < target {
			low = mid + 1
		} else {
			high = mid - 1
		}
	}
	return 0, false
}
