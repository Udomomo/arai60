package main

import "slices"

func intersection(nums1 []int, nums2 []int) []int {
	slices.Sort(nums1)
	slices.Sort(nums2)

	nums1Pointer := 0
	nums2Pointer := 0
	intersection := []int{}

	for nums1Pointer < len(nums1) && nums2Pointer < len(nums2) {
		if nums1[nums1Pointer] < nums2[nums2Pointer] {
			nums1Pointer++
			continue
		}
		if nums1[nums1Pointer] > nums2[nums2Pointer] {
			nums2Pointer++
			continue
		}

		// nums1とnums2がともにソート済みであるため、intersectionの値もソートされた状態で入る。
		// このため、intersectionに同じ値を重複して入れないためには、末尾の値を見るだけでよい。
		if len(intersection) == 0 || nums1[nums1Pointer] != intersection[len(intersection)-1] {
			intersection = append(intersection, nums1[nums1Pointer])
		}
		nums1Pointer++
		nums2Pointer++
	}

	return intersection
}
