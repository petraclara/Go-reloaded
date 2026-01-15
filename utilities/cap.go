package utilities

func Cap(text string) string {
	srune := []rune(text)
	newword := true
	for i := 0; i < len(srune); i++ {
		if (srune[i] >= 'a' && srune[i] <= 'z') || (srune[i] >= 'A' && srune[i] <= 'Z') || (srune[i] >= '0' && srune[i] <= '9') {
			if newword && srune[i] >= 'a' && srune[i] <= 'z' {
				srune[i] -= 32
			} else if !newword && srune[i] >= 'A' && srune[i] <= 'Z' {
				srune[i] += 32
			}
			newword = false
		} else {
			newword = true
		}
	}
	return string(srune)
}

func Capitalize(s []string) []string{
	for i := len(s)-1;i>0; i--{
		if s[i] == "(cap)"{
			s[i-1] =Cap(s[i-1])
			s = append(s[:i],s[i+1:]...)
		}

	}
	return s
}
