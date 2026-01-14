package utilities

func Capitalize(text string) string {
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
