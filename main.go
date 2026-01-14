package main

import (
	"fmt" 
	"os"
	//"strings"
	"piscine/utilities"
	)

func main(){
	args := os.Args

	if len(args )< 3{
		fmt.Println("Usage: go run . <input_file> <output_file>")
		return
	}	
	inputFile := os.Args[1]
	//outputFile := os.Args[2]

	//display content
	data, err := os.ReadFile(inputFile)
	if err !=nil{
		fmt.Println("Error reading file")
		return
	}
	text := string(data)
		//result:= utilities.ToLower("Hey CLAe")
	//fmt.Println(result)
	words:=utilities.SplitWhiteSpaces(text)
	//fmt.Println(words)

	for i, word := range words{
		if word == "(low)" {
			words[i-1] = utilities.ToLower(words[i-1])
		}
		if word == "(cap)" {
			words[i-1] = utilities.Capitalize(words[i-1])

		}
		if word == "(hex)" {
			words[i-1] = utilities.HextoDecimal(words[i-1])

		}

		}
		
	fmt.Println(words)
	
	//split data

}