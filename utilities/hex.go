package utilities

func HextoDecimal(hex string) int{
	result := 0

	for i := 0; i < len(hex); i++ {
		result *= 16
		x := hex[i]

		if x >= '0' && x <= '9' {
			result += int(x - '0')
		} else if x >= 'A' && x <= 'F' {
			result += int(x-'A') + 10
		} else if x >= 'a' && x <= 'f' {
			result += int(x-'a') + 10
		}
	}
	return result
}