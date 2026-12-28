package main

import "strings"

func numUniqueEmails(emails []string) int {
	domainToLocalNames := map[string]map[string]bool{}
	uniqueEmailCount := 0

	for _, email := range emails {
		splitEmail := strings.Split(email, "@")
		local, domain := splitEmail[0], splitEmail[1]

		localBeforeAlias := strings.SplitN(local, "+", 2)[0]
		canonicalizedLocal := strings.ReplaceAll(localBeforeAlias, ".", "")

		localNameSet, ok := domainToLocalNames[domain]
		if !ok {
			newLocalNameSet := map[string]bool{canonicalizedLocal: true}
			domainToLocalNames[domain] = newLocalNameSet
			uniqueEmailCount++
			continue
		}

		if _, ok := localNameSet[canonicalizedLocal]; !ok {
			localNameSet[canonicalizedLocal] = true
			uniqueEmailCount++
		}
	}

	return uniqueEmailCount
}
