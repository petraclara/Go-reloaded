package utilities

import (
	"strconv"
	"fmt"
)

func HextoDecimal(hexstring []string) []string{
	for i, word := range hexstring{
		if word == "(hex)"{
			decimalValue, err := strconv.ParseInt(hexstring[i-1], 16,64)
			if err != nil{
				fmt.Println("Error during conversion")
		}
		hexstring[i-1] = strconv.Itoa(int(decimalValue))

		hexstring = append(hexstring[:i], hexstring[i+1:]...)
		}
	}
	
	return hexstring
}