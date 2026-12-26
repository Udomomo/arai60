package main

func twoSum(nums []int, target int) []int {
	numToIndex := map[int]int{}

	for i, num := range nums {
		counterpartIndex, ok := numToIndex[target-num]
		if ok {
			return []int{i, counterpartIndex}
		}
		numToIndex[num] = i
	}

	return []int{}
}
