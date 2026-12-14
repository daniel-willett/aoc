#!/usr/bin/python3

import re

def calculateNext(data,acc):
    ifCheck = re.search("if",data)
    if ifCheck:
        condition = re.search(">",data)
        value = re.search("[<>] (-?[0-9]+)",data)
        print(acc)
        print(type(acc))
        if condition:
            if not (acc > int(value.group(1))):
                return acc
        else:
            if not (acc < int(value.group(1))):
                return acc

    opperator = re.search("(acc)? [-+] (acc)?", data)
    value = re.search("[-+] (-?[0-9]+)", data)
    if value:
        val = int(value.group(1))
    else:
        value = re.search("(-?[0-9]+) [-+]", data)
        val = int(value.group(1))
    match opperator.group():
        case "+ acc":
            return acc + val
        case "acc +":
            return acc + val
        case "acc -":
            return acc - val
        case "- acc":
            return val - acc


"""
file = open("day11-input")
rows = []
for line in file:
    rows.append(line.rstrip('\n'))
file.close()
"""

#Test
rows = [
"acc = acc + 48 if acc < 460",
"acc = 1538 - acc",
"acc = 2109 - acc if acc > 1055",
"acc = acc + 513",
"acc = acc + -8 if acc > 1554",
"acc = 3937 - acc",
"acc = 4773 - acc if acc > 2385",
"acc = acc + 1 if acc > 2380",
"acc = 4765 - acc if acc < 2382",
"acc = acc + -1 if acc < 2384",
"acc = 4769 - acc if acc < 2385",
"acc = acc + -359"
]

acc = 2026
for data in rows:
    print(data)
    print(acc)
    acc = calculateNext(data,acc)

print(acc)
