package utilities


import (
	"strings"
)

func FixPunc(s []string) []string {
	var result []string

	isPunct := func(word string) bool {
		for _, r := range word {
			if !strings.ContainsRune(".,!?:;", r) {
				return false
			}
		}
		return true
	}

	for _, word := range s {
		if isPunct(word) && len(result) > 0 {
			result[len(result)-1] += word
		} else {
			result = append(result, word)
		}
	}

	return result
}