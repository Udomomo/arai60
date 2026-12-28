package main

func intersection(nums1, nums2 []int) []int {
	// num1の数字がnum2にも共通して出現しているかを記録したmap。
	num1ToIntersecting := map[int]bool{}

	// nums1の数字だけを入れていく。この時点では値は全てfalseにしておく。
	for _, num1 := range nums1 {
		num1ToIntersecting[num1] = false
	}

	// mapの数字がnums2にもあれば、記録したうえでmapの値をtrueにしておく。
	commonNums := []int{}
	for _, num2 := range nums2 {
		if value, ok := num1ToIntersecting[num2]; ok && !value {
			commonNums = append(commonNums, num2)
			num1ToIntersecting[num2] = true
		}
	}

	return commonNums
}
