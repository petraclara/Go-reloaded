package utilities

import "strings"

func FixPunc(s []string) []string {
	var result []string
	punctuation := ".,!?:;"

	for _, word := range s {

		// Case 1: word is ONLY punctuation
		isOnlyPunct := true
		for _, r := range word {
			if !strings.ContainsRune(punctuation, r) {
				isOnlyPunct = false
				break
			}
		}

		if isOnlyPunct && len(result) > 0 {
			result[len(result)-1] += word
			continue
		}

		// Case 2: word STARTS with punctuation
		for len(word) > 0 &&
			strings.ContainsRune(punctuation, rune(word[0])) &&
			len(result) > 0 {

			result[len(result)-1] += string(word[0])
			word = word[1:]
		}

		if word != "" {
			result = append(result, word)
		}
	}

	return result
}



// package utilities


// import (
// 	"strings"
// )

// func FixPunc(s []string)[]string{
// 	punctuationMarks:= []string{",",".","!","?",":",";","..."}

// 	for i, word :=range s{
// 		for j:= 0; j<len(punctuationMarks);j++{
// 			if strings.HasPrefix(word,punctuationMarks[j]) && !strings.HasSuffix(word,punctuationMarks[j]){
// 				s[i-1]+=punctuationMarks[j]
// 				s[i]=s[i][1:]

// 			}
// 		}
// 	}

// 	for i, word :=range s{
// 		for j:= 0; j<len(punctuationMarks);j++{
// 			if strings.HasPrefix(word,punctuationMarks[j]) && !strings.HasSuffix(word,punctuationMarks[j]) && i ==len(s)-1{
// 				s[i-1]+=punctuationMarks[j]
// 				s =s[:len(s)-1]
// 				i--
// 				break

// 			}
// 		}
// 	}

// 	for i, word :=range s{
// 		for j:= 0; j<len(punctuationMarks);j++{
// 			if strings.HasPrefix(word,punctuationMarks[j]) && strings.HasSuffix(word,punctuationMarks[j]) && i!= len(s)-1{
// 				s[i-1]+=punctuationMarks[j]
// 				s= append(s[:i],s[i+1:]...)
// 				i--

// 			}
// 		}
// 	}
// 	return s
// }

// func FixPunc(s []string) []string {
// 	var result []string

// 	isPunct := func(word string) bool {
// 		for _, r := range word {
// 			if !strings.ContainsRune(".,!?:;", r) {
// 				return false
// 			}
// 		}
// 		return true
// 	}

// 	for _, word := range s {
// 		if isPunct(word) && len(result) > 0 {
// 			result[len(result)-1] += word
// 		} else {
// 			result = append(result, word)
// 		}
// 	}

// 	return result
// }