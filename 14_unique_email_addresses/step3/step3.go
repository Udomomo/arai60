package main

import "strings"

func numUniqueEmails(emails []string) int {
	domainToLocalNameSet := map[string]map[string]bool{}
	uniqueLocalNameCount := 0

	for _, email := range emails {
		local, domain, _ := strings.Cut(email, "@")
		localBeforeAlias, _, _ := strings.Cut(local, "+")
		trimmedLocal := strings.ReplaceAll(localBeforeAlias, ".", "")

		localNameSet, ok := domainToLocalNameSet[domain]
		if !ok {
			domainToLocalNameSet[domain] = map[string]bool{trimmedLocal: true}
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
