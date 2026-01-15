package utilities

import (
	"strings"
	"strconv"
)

func ExtractNum(s string) int{
	s = strings.TrimSuffix(s, ")")
	num, _:= strconv.Atoi(s)
	return num
}

func CaseNum( s []string) []string{
	for i, word := range s{
		if word == "(cap,"{
			Number := ExtractNum(s[i+1])
			for j:=0; j<Number;j++{
			s[i-j] = strings.ToUpper(s[i-j])
		}
		}
		s = append(s[:i],s[i+2:]...)
	}
	return s
}