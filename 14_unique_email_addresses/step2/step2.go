package main

import (
	"strings"
)

func numUniqueEmails(emails []string) int {
	uniqueEmails := map[string]bool{}

	for _, email := range emails {
		local, domain, _ := strings.Cut(email, "@")
		localBeforeAlias, _, _ := strings.Cut(local, "+")
		canonicalizedLocal := strings.ReplaceAll(localBeforeAlias, ".", "")

		canonicalizedEmail := canonicalizedLocal + "@" + domain
		uniqueEmails[canonicalizedEmail] = true
	}

	numUniqueEmails := 0
	for range uniqueEmails {
		numUniqueEmails++
	}
	return numUniqueEmails
}
