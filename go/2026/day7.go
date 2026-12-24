package main

import (
	"fmt"
	"os"
	"github.com/daniel-willett/common-go-methods"
	"regexp"
	"strconv"
)

func searchFor(point string, rows []string) [2]int {
	data := ""
	for _, row := range rows {
		if string(row[:len(point)+1])==point+" " {
			data = row
			break
		}
	}

	x := regexp.MustCompile("at|between|from")
	matched := x.FindStringSubmatch(data) //x.group() in python as array

	pointsRegex := regexp.MustCompile("([A-Z]+)")
	points := pointsRegex.FindAllString(data,-1) //Points array

	numsRegex := regexp.MustCompile("(-?[0-9]+)")
	nums := numsRegex.FindAllString(data,-1) //Nums array

	switch matched[0] {
	case "at":
		first, _ := strconv.Atoi(nums[0])
		second, _ := strconv.Atoi(nums[1])
		result := [2]int{first, second}
		return result

	case "between":
		newPoint1 := points[1]
		newPoint2 := points[2]
		temp1 := searchFor(newPoint1, rows)
		temp2 := searchFor(newPoint2, rows)
		result := [2]int{0,0}

		result[0] = (temp1[0]+temp2[0])/2
		result[1] = (temp1[1]+temp2[1])/2

		return result

	case "from":
		newPoint1 := points[1]
		temp1 := searchFor(newPoint1, rows)

		first, _ := strconv.Atoi(nums[0])
                second, _ := strconv.Atoi(nums[1])
		temp2 := [2]int{first,second}
		result := [2]int{0,0}

		result[0] = temp1[0]+temp2[0]
		result[1] = temp1[1]+temp2[1]

		return result

	default:
		panic("Oh no")
	}
}

func solve(rows []string) [2]int {
	result := searchFor("SHOVEL", rows)
	return result
}

func main(){
	//----This is how we'll be extracting the input----
	data, err := os.ReadFile("day7-input")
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

