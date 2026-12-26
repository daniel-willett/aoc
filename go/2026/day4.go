package main

import (
	"fmt"
	"os"
	"github.com/daniel-willett/common-go-methods"
	"regexp"
)

func padding(guess string) string {
	paddedGuess := ""
	for len(paddedGuess)<20{
		paddedGuess += guess
	}
	return paddedGuess
}

func solve(rows []string) int {
	for index, _ := range rows{
		rows[index] = string(common.Replace(string(rows[index]),"?","."))
	}

	colours := "roygbv"
	total := 0

	for _, pattern := range rows{
		coloursSeen := ""
		for _, char := range pattern{
			if len(common.GetIndexOf(colours,string(char)))!=0 && len(common.GetIndexOf(coloursSeen,string(char)))==0{
				coloursSeen += string(char)
			}
		}
		if coloursSeen==""{
			total+=1
			continue
		}
		length := 1
		barcodeFound := false

		for length<=len(pattern) && barcodeFound==false{
			arr := common.Product(coloursSeen,length)
			result := []string{}
			for _, c := range arr{
				temp := common.Join(c,"")
				result = append(result, temp)
			}
			for _, guess := range result{
				paddedGuess := padding(string(guess))
				check, _ := regexp.MatchString(pattern, paddedGuess)
				if check==true{
					total += length
					barcodeFound = true
					break
				}
			}
			length += 1
		}
	}
	return total
}

func main(){
	//----This is how we'll be extracting the input----
	data, err := os.ReadFile("day4-input")
	if err!=nil{
		panic(err)
	}
	input := string(data)
	rows := common.Split(input, "\n")
	rows = rows[:len(rows)-1] //There's a trailing "" we need to get rid of
	//----This is how we'll be extracting the input----

	result := solve(rows)

	fmt.Println(result)
}

