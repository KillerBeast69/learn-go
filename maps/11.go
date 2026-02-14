package main

import (
	"strings"
)

func countDistinctWords(messages []string) int {
	unique := make(map[string]struct{})
	for _, message := range messages {
		words := strings.Fields(message)
		for _, word := range words {
			lowerword := strings.ToLower(word)
			unique[lowerword] = struct{}{}
		}
	}
	return len(unique)
}

func main() {}
