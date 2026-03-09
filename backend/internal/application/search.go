package application

import "strings"

// escapeLikePattern escapes special characters in the input string for use in SQL LIKE queries.
func escapeLikePattern(input string) string {
	if input == "" {
		return ""
	}

	replacer := strings.NewReplacer(
		"\\", "\\\\",
		"%", "\\%",
		"_", "\\_",
	)

	return replacer.Replace(input)
}
