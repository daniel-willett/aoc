#!/usr/bin/python3

file = open("day2-input")
rows = []
for line in file:
    rows.append(line.rstrip('\n'))
file.close()

puzzleInput = rows[0]
#puzzleInput = "roygbvroygbvroygbv"

order = "rvbgyo"
numbers = ""
for char in puzzleInput:
    numbers += str(order.index(char))

sortedNums = sorted(numbers)
newInput=""
for char in sortedNums:
    newInput += order[int(char)]

print(newInput)
colours = "roygbv"
total=0
currentIndex=0
currentColour = "r"

for index in range(len(newInput)):
    char = newInput[index]
    indexInColours = colours.index(char)
    difference = indexInColours-currentIndex
    if difference<=0:
        difference += 6
    total+=difference
    currentColour = char
    currentIndex = indexInColours

print(total)
