package main

import (
	"fmt"
	"os"
	"github.com/daniel-willett/common-go-methods"
)
func solve(puzzleInput string) int{
	colours := "roygbv"
	total := 0
	currentIndex := 0

	for _, val := range puzzleInput{
		char := string(val)
		temp := common.GetIndexOf(colours, char)
		indexInColours := temp[0]
		difference := indexInColours - currentIndex
		if difference<=0{
			difference += 6
		}
		total += difference
		currentIndex = indexInColours
	}
	return total
}

func sort(puzzleInput string) string{
	order := "rvbgyo"
	numbers := []int{}
	for _, char := range puzzleInput{
		temp := common.GetIndexOf(order, string(char))
		numbers = append(numbers, temp[0])
	}

	sortedNums := common.BubbleSort(numbers)
	newInput := ""
	for _, val := range sortedNums{
		newInput += string(order[val])
	}
	return newInput
}

func main(){
	//----This is how we'll be extracting the input----
	data, err := os.ReadFile("day2-input")
	if err!=nil{
		panic(err)
	}
	input := string(data)
	rows := common.Split(input, "\n")
	rows = rows[:len(rows)-1] //There's a trailing "" we need to get rid of
	//----This is how we'll be extracting the input----

	puzzleInput := rows[0]
	puzzleInput = sort(puzzleInput)

	result := solve(puzzleInput)

	fmt.Println(result)
}

