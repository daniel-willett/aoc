#!/usr/bin/python3

from itertools import product
import re

def padding(guess):
    paddedGuess = ""
    while len(paddedGuess)<20:
        paddedGuess += guess
    return paddedGuess


file = open("day4-input")
puzzleInput = ""
for line in file:
    puzzleInput += line.rstrip('\n')
file.close()

puzzleInput = puzzleInput.replace("?",".")

colours = "roygbv"
total = 0

coloursSeen = ""
for char in puzzleInput:
    if char in colours and char not in coloursSeen:
        coloursSeen += char
print(coloursSeen)
length = 1
barcodeFound = False
while length<=len(puzzleInput) and barcodeFound==False:
    arr = product(coloursSeen,repeat=length)
    result = []
    for c in arr:
        result.append(''.join(c))
    for guess in result:
        paddedGuess = padding(guess)
        x = re.search(puzzleInput, paddedGuess)
        if x:
            print(length)
            total += length
            barcodeFound = True
            break
    length+=1

print(total)

