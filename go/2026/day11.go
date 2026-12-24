package main

import (
	"fmt"
	"os"
	"github.com/daniel-willett/common-go-methods"
	"regexp"
	"strconv"
)

func calculateNext(data string, acc int) int{
	ifCheck, _ := regexp.MatchString("if", data)
	if ifCheck==true{
		condition, _ := regexp.MatchString(">", data)
		valueRegex := regexp.MustCompile("[<>] (-?[0-9]+)")
		valueArr := valueRegex.FindStringSubmatch(data)
		value, _ := strconv.Atoi(valueArr[1])
		if condition==true{
			if !(acc>value){
				return acc
			}
		} else {
			if !(acc<value){
				return acc
			}
		}
	}

	valueRegex := regexp.MustCompile("[-+] (-?[0-9]+)")
	valueArr := valueRegex.FindStringSubmatch(data)
	value := 0
	if len(valueArr)!=0{
		value, _ = strconv.Atoi(valueArr[1])
	} else {
		valueRegex = regexp.MustCompile("(-?[0-9]+) [-+]")
		valueArr = valueRegex.FindStringSubmatch(data)
		value, _ = strconv.Atoi(valueArr[1])
	}


	opperatorRegex := regexp.MustCompile("(acc)? [-+] (acc)?")
	opperatorArr := opperatorRegex.FindStringSubmatch(data)
	opperator := opperatorArr[0]

	switch opperator{
	case " + acc":
            return acc + value
        case "acc + ":
            return acc + value
        case "acc - ":
            return acc - value
        case " - acc":
            return value - acc
        default:
            panic("oh no")
	}
}

func solve(rows []string) int {
	acc := 2026
	for _, data := range rows {
		acc = calculateNext(data,acc)
	}
	return acc
}

func main(){
	//----This is how we'll be extracting the input----
	data, err := os.ReadFile("day11-input")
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

