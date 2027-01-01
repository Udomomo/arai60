package main

func subarraySum(nums []int, k int) int {
	sumsFromStart := map[int]int{}

	sum := 0
	for i, num := range nums {
		sum += num
		sumsFromStart[i] = sum
	}
	sumsFromStart[-1] = 0

	indexesBySum := map[int][]int{}
	for k, v := range sumsFromStart {
		indexesBySum[v] = append(indexesBySum[v], k)
	}
	indexesBySum[0] = append(indexesBySum[0], -1)

	count := 0
	for i := -1; i < len(nums); i++ {
		targetSum := sumsFromStart[i] + k
		indexes := indexesBySum[targetSum]
		for _, index := range indexes {
			if index > i {
				count++
			}
		}
	}

	return count
}
