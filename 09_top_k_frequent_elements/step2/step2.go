package main

type NumFrequency struct {
	Num   int
	Count int
}

func topKFrequent(nums []int, k int) []int {
	numToCount := map[int]int{}
	for _, num := range nums {
		numToCount[num]++
	}

	var elements []NumFrequency
	for k, v := range numToCount {
		elements = append(elements, NumFrequency{k, v})
	}

	heapSort(elements)

	var results []int
	for i, element := range elements {
		if i >= k {
			break
		}
		results = append(results, element.Num)
	}
	return results
}

func heapSort(list []NumFrequency) {
	if len(list) == 0 {
		return
	}

	// まず、list全体が親の値 <=　子の値となるようなヒープになるよう再構築する。
	// 葉の部分の要素はsiftdownさせる意味がないので、下から2層目の最後から開始していく。
	for i := len(list)/2 - 1; i >= 0; i-- {
		siftDown(list, i, len(list)-1)
	}

	// 根と末尾を入れ替えることで、末尾は全体の最小で確定する。
	// 残りの部分で再度ヒープを構築して入れ替える作業を繰り返す。
	for i := len(list) - 1; i > 0; i-- {
		list[0], list[i] = list[i], list[0]
		siftDown(list, 0, i-1)
	}
}

func siftDown(list []NumFrequency, index int, lastUnorderedIndex int) {
	rootIndex := index
	for {
		leftChildIndex := 2*rootIndex + 1
		if leftChildIndex > lastUnorderedIndex {
			break
		}
		rightChildIndex := leftChildIndex + 1

		var smallerChildIndex int
		if rightChildIndex <= lastUnorderedIndex && list[rightChildIndex].Count < list[leftChildIndex].Count {
			smallerChildIndex = rightChildIndex
		} else {
			smallerChildIndex = leftChildIndex
		}

		if list[rootIndex].Count <= list[smallerChildIndex].Count {
			break
		}

		list[rootIndex], list[smallerChildIndex] = list[smallerChildIndex], list[rootIndex]
		rootIndex = smallerChildIndex
	}
}
