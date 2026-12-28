package main

import "slices"

func intersection(nums1 []int, nums2 []int) []int {
	slices.Sort(nums1)
	slices.Sort(nums2)

	nums1Index := 0
	nums2Index := 0
	intersection := []int{}

	for nums1Index < len(nums1) && nums2Index < len(nums2) {
		num1 := nums1[nums1Index]
		num2 := nums2[nums2Index]

		if num1 < num2 {
			nums1Index++
			continue
		}
		if num1 > num2 {
			nums2Index++
			continue
		}

		if len(intersection) == 0 || num1 != intersection[len(intersection)-1] {
			intersection = append(intersection, num1)
		}

		nums1Index++
		nums2Index++
	}

	return intersection
}
