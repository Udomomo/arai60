package main

type Element struct {
	Num   int
	Count int
}

func topKFrequent(nums []int, k int) []int {
	countMap := map[int]int{}
	for _, num := range nums {
		count, ok := countMap[num]
		if !ok {
			count = 0
		}
		countMap[num] = count + 1
	}

	var elements []Element
	for k, v := range countMap {
		elements = append(elements, Element{k, v})
	}

	sortedElements := mergeSort(elements)

	var results []int
	for i, element := range sortedElements {
		if i >= k {
			break
		}
		results = append(results, element.Num)
	}
	return results
}

func mergeSort(list []Element) []Element {
	if len(list) <= 1 {
		return list
	}
	size := len(list) - 1

	left := mergeSort(list[:(size/2 + 1)])
	right := mergeSort(list[(size/2 + 1):])

	i, j := 0, 0

	var merged []Element
	for i < len(left) && j < len(right) {
		if left[i].Count >= right[j].Count {
			merged = append(merged, left[i])
			i++
		} else {
			merged = append(merged, right[j])
			j++
		}
	}

	merged = append(merged, left[i:]...)
	merged = append(merged, right[j:]...)
	return merged
}
