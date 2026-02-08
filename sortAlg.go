package algos

func HoarSort(arr []int) []int {
	// прекращение рекурсии
	if len(arr) == 0 || len(arr) < 2 {
		return arr
	}
	pivot := 0
	// выбираем медиану из 3 чисел и определяем её как опорную точку
	if arr[0] > arr[len(arr)-1] {
		if arr[(len(arr)-1)/2] > arr[0] {
			pivot = 0
		} else if arr[len(arr)-1] > arr[(len(arr)-1)/2] {
			pivot = len(arr) - 1
		}
	} else {
		pivot = (len(arr) - 1) / 2
	}
	// базовый алгоритм сортировки
	var left, right []int
	for i := 0; i < len(arr); i++ {
		if i == pivot {
			continue
		}

		if arr[i] <= arr[pivot] {
			left = append(left, arr[i])
		} else {
			right = append(right, arr[i])
		}
	}
	// если массив достаточно большой, запускаем много поточную сортировку
	if len(arr) >= 1000 {
		leftChan := make(chan []int)
		rightChan := make(chan []int)

		//отдельная горутина для сортировки левой части
		go func() {
			leftChan <- HoarSort(left)
		}()
		// такая же для правой
		go func() {
			rightChan <- HoarSort(right)
		}()

		//ждем выполнения обеих
		sortedLeft := <-leftChan
		sortedRight := <-rightChan

		// собираем результат
		res := append(sortedLeft, arr[pivot])
		res = append(res, sortedRight...)

		return res
	}
	// стандартный сбор для не больших массивов
	sortedLeft := HoarSort(left)
	sortedRight := HoarSort(right)

	res := append(sortedLeft, arr[pivot])
	res = append(res, sortedRight...)

	return res
}
