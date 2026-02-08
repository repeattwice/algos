package algos

func BinarySearch(arr []int, x int) int {
	left := 0
	right := len(arr) - 1
	// ищем серединку и от нее отталкиваемся
	for left <= right {
		mid := left + (right-left)/2
		if arr[mid] == x {
			return mid
		}
		// отбрасываем левую часть
		if arr[mid] < x {
			left = mid + 1
			// отбрасываем правую
		} else {
			right = mid - 1
		}
	}
	return -1
}
