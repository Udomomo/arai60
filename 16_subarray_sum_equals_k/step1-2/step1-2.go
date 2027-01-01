package main

func subarraySum(nums []int, k int) int {
	indexesBySum := map[int][]int{
		0: []int{-1},
	}

	subArrayCount := 0
	sumFromHead := 0
	for i, num := range nums {
		sumFromHead += num
		targetSum := sumFromHead - k
		subArrayCount += len(indexesBySum[targetSum])

		indexesBySum[sumFromHead] = append(indexesBySum[sumFromHead], i)
	}

	return subArrayCount
}
