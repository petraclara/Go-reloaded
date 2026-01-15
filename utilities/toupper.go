package utilities

import "strings"

func ToUpper( s []string) []string{
	for i, word := range s{
		if word == "(up)" && i >0{
			s[i-1] = strings.ToUpper(s[i-1])
			s = append(s[:i],s[i+1:]...)
		}
	}
	return s
}