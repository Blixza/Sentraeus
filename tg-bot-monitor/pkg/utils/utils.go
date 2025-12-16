package utils

import (
	"strings"
)

func TruncateString(s string, maxLength int) string {
	if len(s) <= maxLength {
		return s
	}
	return s[:maxLength] + "..."
}

func ContainsURL(text string) bool {
	return strings.Contains(text, "http://") || strings.Contains(text, "https://")
}

func ExtractURLs(text string) []string {
	var urls []string
	words := strings.Fields(text)

	for _, word := range words {
		if strings.HasPrefix(word, "http://") || strings.HasPrefix(word, "https://") {
			urls = append(urls, word)
		}
	}

	return urls
}
