package main

import "strings"

func numUniqueEmails(emails []string) int {
	domainToLocalNames := map[string]map[string]bool{}
	uniqueLocalNameCount := 0

	for _, email := range emails {
		local, domain, _ := strings.Cut(email, "@")
		localBeforeAlias, _, _ := strings.Cut(local, "+")
		trimmedLocal := strings.ReplaceAll(localBeforeAlias, ".", "")

		localNameSet, ok := domainToLocalNames[domain]
		if !ok {
			domainToLocalNames[domain] = map[string]bool{trimmedLocal: true}
			uniqueLocalNameCount++
			continue
		}

		if _, ok := localNameSet[trimmedLocal]; !ok {
			localNameSet[trimmedLocal] = true
			uniqueLocalNameCount++
		}
	}

	return uniqueLocalNameCount
}
