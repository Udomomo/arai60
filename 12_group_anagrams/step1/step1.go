package main

import (
	"slices"
)

func groupAnagrams(strs []string) [][]string {
	anagramGroups := [][]string{}
	sortedStrToGroupIndex := make(map[string]int)

	for _, str := range strs {
		runes := []rune(str)
		slices.Sort(runes)
		sortedStr := string(runes)

		groupMemberCount, ok := sortedStrToGroupIndex[sortedStr]
		if ok {
			anagramGroups[groupMemberCount] = append(anagramGroups[groupMemberCount], str)
		} else {
			anagramGroups = append(anagramGroups, []string{str})
			sortedStrToGroupIndex[sortedStr] = len(anagramGroups) - 1
		}
	}

	return anagramGroups
}
