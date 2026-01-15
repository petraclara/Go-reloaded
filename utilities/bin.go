package utilities

import (
	"strconv"
	"fmt"
)

func BinaryToDec(binstring []string)[]string{
	 for i, word := range binstring{
		if word == "(bin)"{
			decimalValue,err := strconv.ParseInt(binstring[i-1], 2, 64)
			if err != nil{
				fmt.Println("Error during conversion")
			}
			binstring[i-1]= strconv.Itoa(int(decimalValue))
			binstring = append(binstring[:i], binstring[i+1:]...)
		}
	}
	 return binstring
}