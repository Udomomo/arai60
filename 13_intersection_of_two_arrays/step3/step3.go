package main

import "slices"

func intersection(nums1 []int, nums2 []int) []int {
	slices.Sort(nums1)
	slices.Sort(nums2)

	nums1Pointer := 0
	nums2Pointer := 0
	intersection := []int{}

	for nums1Pointer < len(nums1) && nums2Pointer < len(nums2) {
		num1 := nums1[nums1Pointer]
		num2 := nums2[nums2Pointer]

		if num1 < num2 {
			nums1Pointer++
			continue
		}
		if num1 > num2 {
			nums2Pointer++
			continue
		}

		if len(intersection) == 0 || num1 != intersection[len(intersection)-1] {
			intersection = append(intersection, num1)
		}

		nums1Pointer++
		nums2Pointer++
	}

	return intersection
}
