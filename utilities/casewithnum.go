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
		if word == "(cap," && i>0{
			Number := ExtractNum(s[i+1])
			for j:=1; j<=Number;j++{
			s[i-j] = Cap(s[i-j])
		}
		s = append(s[:i],s[i+2:]...)
	}
	if word == "(low," && i>0{
			Number := ExtractNum(s[i+1])
			for j:=1; j<=Number;j++{
			s[i-j] = strings.ToLower(s[i-j])
		}
		s = append(s[:i],s[i+2:]...)
	}
	if word == "(up," && i>0{
			Number := ExtractNum(s[i+1])
			for j:=1; j<=Number;j++{
			s[i-j] = strings.ToUpper(s[i-j])
		}
		s = append(s[:i],s[i+2:]...)
	}
	}

	return s
}