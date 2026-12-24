package main

import (
	"maps"
	"slices"
)

func intersection(nums1 []int, nums2 []int) []int {
	uniqueNums1 := map[int]bool{}
	for _, num1 := range nums1 {
		uniqueNums1[num1] = true
	}

	intersection := map[int]bool{}
	for _, num2 := range nums2 {
		if _, ok := uniqueNums1[num2]; ok {
			intersection[num2] = true
		}
	}

	return slices.Collect(maps.Keys(intersection))
}
