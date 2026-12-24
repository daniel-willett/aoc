package main

import (
	"fmt"
	"os"
	"github.com/daniel-willett/common-go-methods"
	"regexp"
	"strconv"
)

func solve(rows []string) string {
	seedRegex := regexp.MustCompile(" ([a-z]+)")
	seedArr := seedRegex.FindStringSubmatch(rows[0])
	seed := seedArr[0]
	seed = string(seed[1:len(seed)]) //It appears capture groups don't work like they're supposed to (i'm probably just doing it wrong). This gets rid of the trailing whitespace, " ", at the front

	numsRegex := regexp.MustCompile("([0-9]+)")
	nums := numsRegex.FindAllString(rows[1]+rows[2],-1)
	startPos, _ := strconv.Atoi(nums[0])
	passwordLength, _ := strconv.Atoi(nums[1])

	total := startPos + passwordLength
	index := 0
	selected := ""
	for len(seed)<total{
		selected = string(seed[index:2*index+1])
		seed += common.Reverse(selected)
		index += 1
	}
	result := string(seed[startPos-1:startPos+passwordLength-1])
	return result
}

func main(){
	//----This is how we'll be extracting the input----
	data, err := os.ReadFile("day8-input")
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

