package main

func firstUniqChar(s string) int {
	uniqCharToIndex := map[rune]int{}

	for index, rune := range s {
		_, ok := uniqCharToIndex[rune]
		if ok {
			uniqCharToIndex[rune] = -1
		} else {
			uniqCharToIndex[rune] = index
		}
	}

	firstUniqCharIndex := -1
	for _, num := range uniqCharToIndex {
		if num < 0 {
			continue
		}

		if firstUniqCharIndex == -1 || num < firstUniqCharIndex {
			firstUniqCharIndex = num
		}
	}

	return firstUniqCharIndex
}
