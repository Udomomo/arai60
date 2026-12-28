package main

func firstUniqChar(s string) int {
	charCount := map[rune]int{}

	for _, rune := range s {
		charCount[rune]++
	}

	for index, rune := range s {
		if charCount[rune] == 1 {
			return index
		}
	}
	return -1
}
