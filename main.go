package main

import (
	"fmt" 
	"os"
	//"piscine/utilities"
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
	fmt.Println(text)
}