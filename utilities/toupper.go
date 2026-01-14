package utilities

func ToUpper( s string) string{
	var result string
	for _, char := range s{
		if char >= 'a' && char <= 'z'{
			char -=32
		}
		result+= string(char)
	}
	return result
}