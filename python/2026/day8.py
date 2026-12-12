#!/usr/bin/python3

import re

file = open("day8-input")
rows = []
for line in file:
    rows.append(line.rstrip('\n'))
file.close()

x = re.search(" ([a-z]+)", rows[0])
string = x.group(1)
#print(string)

y = re.findall("([0-9]+)", rows[1]+rows[2])
startPos = int(y[0])
passwordLength = int(y[1])
#print(startPos)
#print(passwordLength)

total = startPos + passwordLength
index = 0
while len(string)<total:
    selected = string[index:2*index+1]
    string += selected[::-1]
    index += 1

result = string[startPos-1:startPos+passwordLength-1]
print(result)
