package main

import "strings"

func numUniqueEmails(emails []string) int {
	domainToLocalNames := map[string]map[string]bool{}
	uniqueEmailCount := 0

	for _, email := range emails {
		splitEmail := strings.Split(email, "@")
		local, domain := splitEmail[0], splitEmail[1]

		trimmedLocal := strings.ReplaceAll(strings.SplitN(local, "+", 2)[0], ".", "")

		localNameSet, ok := domainToLocalNames[domain]
		if !ok {
			newLocalNameSet := map[string]bool{trimmedLocal: true}
			domainToLocalNames[domain] = newLocalNameSet
			uniqueEmailCount++
			continue
		}

		if _, ok := localNameSet[trimmedLocal]; !ok {
			localNameSet[trimmedLocal] = true
			uniqueEmailCount++
		}
	}

	return uniqueEmailCount
}
