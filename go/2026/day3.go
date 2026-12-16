package main

import (
	"fmt"
	"os"
	"github.com/daniel-willett/common-go-methods"
)

func numOfSquares(x int, y int, rows []string) int {
	if string(rows[y][x])=="."{
		return 0
	}
	totalSquares := 0
	temp := []int{}
	temp = append(temp, len(rows)-y, len(rows[0])-x)
	closestSide, err := common.Min(temp)
	if err!=nil{
		panic(err)
	}
	for length:=1; length<closestSide; length++{
		if string(rows[y][x])=="#" && string(rows[y+length][x])=="#" && string(rows[y][x+length])=="#" && string(rows[y+length][x+length])=="#"{
			totalSquares += 1
		}
	}
	return totalSquares
}

func solve(rows []string) int {
	total := 0
	for y, _ := range rows{
		for x, _ := range rows[0]{
			total += numOfSquares(x,y,rows)
		}
	}
	return total
}

func main(){
	//----This is how we'll be extracting the input----
	data, err := os.ReadFile("day3-input")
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

