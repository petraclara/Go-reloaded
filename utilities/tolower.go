package utilities

import "strings"

func ToLower(s []string) []string {
    for i:=0;i<len(s);i++{
        if s[i] == "(low)" {
            
            if i>0 {
            s[i-1] = strings.ToLower(s[i-1])
        }
            s = append(s[:i],s[i+1:]...)
            i--
        }
    }
    return s
}
