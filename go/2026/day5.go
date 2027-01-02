package main

import (
	"fmt"
	"os"
	"github.com/daniel-willett/common-go-methods"
	"strconv"
)

func toOctal(nInt int) string {
	if nInt==0{
		return "0"
	}
	remainder := 0
	var quotient int = nInt
	result := ""
	for quotient!=0{
		remainder = quotient % 8
		quotient = quotient / 8
		result += strconv.Itoa(remainder)
	}
	result = common.Reverse(result)
	return result
}

func applyOpperation(n string, op string) string {
	result := ""
	switch string(op[0]){
	case "*":
		opNum, _ := strconv.Atoi(string(op[1]))
		nInt, _ := strconv.Atoi(n)
		temp := opNum * nInt
		result = strconv.Itoa(temp)
	case "/":
		opNum, _ := strconv.Atoi(string(op[1]))
                nInt, _ := strconv.Atoi(n)
		if opNum==0{
			panic("oh no")
		}
                var temp int = nInt / opNum
                result = strconv.Itoa(temp)
	case "o":
		nInt, _ := strconv.Atoi(n)
		result = toOctal(nInt)
	case "b":
		if len(n)==1 {
			result = "0"
		} else {
			result = string(n[:len(n)-1])
		}
	default:
		if len(op)==1{
			if n=="0"{
				result = string(op[0])
			} else {
				result = n + string(op[0])
			}
		} else {
			result = common.Replace(n, string(op[0]), string(op[3]))
		}
	}
	return result
}

func contains(finalNs []int, intN int) bool{
	for _, val := range finalNs{
		if val==intN{
			return true
		}
	}
	return false
}

func solve(rows []string) int {
	puzzleInput := rows[0]
	puzzleInput = common.Replace(puzzleInput, "[", "")
	puzzleInput = common.Replace(puzzleInput, "]", "")
	rows = common.Split(puzzleInput, " ")

	finalNs := []int{}

	for numOfOps:=1; numOfOps<=3; numOfOps++{
		opsList := common.Product("012345678", numOfOps)
		for _, opSeq := range opsList{
			n := "0"
			for index:=0; index<numOfOps; index++{
				val, _ := strconv.Atoi(opSeq[index])
				n = applyOpperation(n, rows[val])
			}
			intN, _ := strconv.Atoi(n)
			if contains(finalNs, intN)==false{
				finalNs = append(finalNs, intN)
			}
		}
	}

	total := 0
	for _, val := range finalNs{
		total += val
	}

	return total
}

func main(){
	//----This is how we'll be extracting the input----
	data, err := os.ReadFile("day5-input")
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
