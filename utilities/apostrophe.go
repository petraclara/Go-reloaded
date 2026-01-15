package utilities

func FixQuotes(s []string) []string {
	var result []string
	inQuote := false

	for i := 0; i < len(s); i++ {
		word := s[i]

		if word == "'" {
			if !inQuote {
				// opening quote → attach to next word
				if i+1 < len(s) {
					result = append(result, "'" + s[i+1])
					i++ // skip next word (already used)
					inQuote = true
				}
			} else {
				// closing quote → attach to previous word
				if len(result) > 0 {
					result[len(result)-1] += "'"
				}
				inQuote = false
			}
		} else {
			result = append(result, word)
		}
	}

	return result
}
