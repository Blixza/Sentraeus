package utils

import (
	"strings"
)

// TruncateString truncates the given string to the specified maximum length.
func TruncateString(s string, maxLength int) string {
	if len(s) <= maxLength {
		return s
	}

	return s[:maxLength] + "..."
}

// ContainsURL returns true if the given text contains a URL.
func ContainsURL(text string) bool {
	return strings.Contains(text, "http://") || strings.Contains(text, "https://")
}

// ExtractURLs returns a slice of URLs found in the given text.
func ExtractURLs(text string) []string {
	var urls []string

	words := strings.FieldsSeq(text)

	for word := range words {
		if strings.HasPrefix(word, "http://") || strings.HasPrefix(word, "https://") {
			urls = append(urls, word)
		}
	}

	return urls
}
