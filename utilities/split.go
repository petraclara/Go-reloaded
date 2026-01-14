package utilities

func SplitWhiteSpaces(s string) []string {
	var result []string
	var word string
	for _, char := range s {
		if char == ' ' || char == '\t' || char == '\n' {
			if len(word) > 0 {
				result = append(result, word)
				word = ""
			}
		} else {
			word = word + string(char)
		}
	}
	if len(word) > 0 {
		result = append(result, word)
	}
	return result
}
