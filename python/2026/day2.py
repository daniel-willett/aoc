#!/usr/bin/python3

file = open("day2-input")
rows = []
for line in file:
    rows.append(line.rstrip('\n'))
file.close()

puzzleInput = rows[0]
#puzzleInput = "vvvvvv"

colours = "roygbv"
total=0
currentIndex=0
currentColour = "r"

for index in range(len(puzzleInput)):
    char = puzzleInput[index]
    indexInColours = colours.index(char)
    difference = indexInColours-currentIndex
    if difference<=0:
        difference += 6
    total+=difference
    currentColour = char
    currentIndex = indexInColours

print(total)
