package utilities

import "strings"

func HandleArticleA(s []string)[]string{
	for i,word := range s{
		if (word == "a" || word =="A") && i+1 < len(s){
			next := strings.TrimLeft(s[i+1], ".,!?;:'\"")
			if next == ""{
				continue
			}
			firstLetter := strings.ToLower(string(next[0]))
				if strings.Contains("aeiouh",firstLetter){
					if word =="A"{
						s[i] = "An"
					}else{
						s[i] = "an"
					}
				}	
		}
					    }
	
	return s
}