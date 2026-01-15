package utilities

import "strings"

func ToLower(s []string) []string {
    for i, word := range s {
        if word == "(low)" {
            s[i-1] = strings.ToLower(s[i-1])
            s = append(s[:i],s[i+1:]...)
        }
    }
    return s
}
