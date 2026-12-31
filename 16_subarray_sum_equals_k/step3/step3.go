package main

func subarraySum(nums []int, k int) int {
	prefixSumToFrequency := map[int]int{0: 1}

	prefixSum := 0
	numSubArray := 0

	for _, num := range nums {
		prefixSum += num
		targetSum := prefixSum - k
		numSubArray += prefixSumToFrequency[targetSum]

		prefixSumToFrequency[prefixSum]++
	}

	return numSubArray
}
