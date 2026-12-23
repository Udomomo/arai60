package main

func groupAnagrams(strs []string) [][]string {
	anagramGroups := [][]string{}
	lowerCaseCountsToGroupIndex := make(map[[26]int]int)

	newAnagramGroupIndex := 0

	for _, str := range strs {
		lowerCaseCounts := [26]int{}

		for _, rune := range str {
			index := int(rune) - int('a')
			lowerCaseCounts[index]++
		}

		groupMemberCount, ok := lowerCaseCountsToGroupIndex[lowerCaseCounts]
		if ok {
			anagramGroups[groupMemberCount] = append(anagramGroups[groupMemberCount], str)
		} else {
			anagramGroups = append(anagramGroups, []string{str})
			lowerCaseCountsToGroupIndex[lowerCaseCounts] = newAnagramGroupIndex
			newAnagramGroupIndex++
		}
	}

	return anagramGroups
}
