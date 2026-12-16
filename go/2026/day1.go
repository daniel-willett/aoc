package main

import (
	"fmt"
	"os"
	"github.com/daniel-willett/common-go-methods"
	"strconv"
)

func getIndex(val string, arr []string) int{
	for index, arrVal := range arr{
		if arrVal==val{
			return index
		}
	}
	return -1
}


func solve(rows []string) int{
	frequencyArr := [][]int{}
	seen := []string{}

	//Populate seen
	for _, val := range rows {
		if getIndex(val,seen)==-1{
			seen = append(seen, val)
		}
	}

	//Pad out frequencyArr
	for _, val := range seen{
		//temp := []int{}
		valNum, err := strconv.Atoi(val)
		if err!=nil{
			panic(err)
		}
		//temp = append(temp, valNum, 0)
		temp := [][]int{{valNum,0}}
		frequencyArr = append(frequencyArr, temp...)
	}


	//Populate frequencyArr
	//For a given value in rows, lookup it's pos in seen and that's the pos for frequencyArr and update the counter
	freqPos := 0
	for _, val := range rows{
		freqPos = getIndex(val, seen)
		frequencyArr[freqPos][1] += 1
	}


	//We need the 3 highest values so we're going to effectively do a max(frequencyArr) and then remove the values 3 times
	runningTotal := 1
	for count:=1; count<=3; count++{
		//Find max frequency & associated value in frequencyArr
		highest := 0
		associatedVal := frequencyArr[0][0]
		indexOfHighest := 0
		for i:=0; i<len(frequencyArr); i++{
			if highest<frequencyArr[i][1]{
				highest = frequencyArr[i][1]
				associatedVal = frequencyArr[i][0]
				indexOfHighest = i
			}
		}
		fmt.Println(associatedVal)
		runningTotal *= associatedVal

		//Remove the highest from the array
		frequencyArr = append(frequencyArr[:indexOfHighest], frequencyArr[indexOfHighest+1:]...)
	}
	return runningTotal
}


func main(){
	//----This is how we'll be extracting the input----
	data, err := os.ReadFile("day1-input")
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
