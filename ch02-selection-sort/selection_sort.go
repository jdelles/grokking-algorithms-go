package selectionsort

func findSmallest(list []int) int {
	smallestIdx := 0

	for idx, val := range list {
		if val < list[smallestIdx] {
			smallestIdx = idx
		}
	}

	return smallestIdx
}

func selectionSort(list []int) []int {
	workingList := append([]int(nil), list...)
	result := make([]int, 0, len(list))

	for len(workingList) > 0 {
		smallest := findSmallest(workingList)                                     // find smallest element
		result = append(result, workingList[smallest])                            // add to result
		workingList = append(workingList[:smallest], workingList[smallest+1:]...) // remove from workingList
	}

	return result
}

func selectionSortInPlace(list []int) {
	for i := 0; i < len(list)-1; i++ {
		minIdx := i + findSmallest(list[i:])
		list[i], list[minIdx] = list[minIdx], list[i]
	}
}
