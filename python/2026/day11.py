#!/usr/bin/python3

import re

file = open("day11-input")
rows = []
for line in file:
    rows.append(line.rstrip('\n'))
file.close()


ifCheck = re.search("if",data)
if ifCheck:
    condition = re.search(">",data)
    value = re.search("[<>] (-?[0-9]+)",data)
    if condition:
        if not acc > int(value.group(1)):
            return acc
    else:
        if not acc < int(value.group(1)):
            return acc
#execute program

