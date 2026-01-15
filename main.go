package main

import (
	"fmt" 
	"os"
	"strings"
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
		//split data
	words:=strings.Fields(text)
	//fmt.Println(words)
	//process the data

	words =utilities.Capitalize(words)
	words =utilities.ToLower(words)
	words =utilities.ToUpper(words)
	words =utilities.CaseNum(words)
	words =utilities.HextoDecimal(words)
	words =utilities.BinaryToDec(words)
	words = utilities.HandleArticleA(words)
	words = utilities.FixPunc(words)
	words = utilities.FixQuotes(words)
	words2 := strings.Join(words, " ")

	os.WriteFile(os.Args[2], []byte(words2), 0644)




		
	//fmt.Println(words)
	
	}