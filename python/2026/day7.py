#!/usr/bin/python3

import re

def searchFor(point):
    data = ""
    for row in rows:
        if row[:len(point)+1]==point+" ":
            data = row
            #print(row[:len(point)])
            break

    x = re.search("at|between|from",data) #Returns a custom class that gets accessed from using `.group()`
    points = re.findall("([A-Z]+)", data) #Returns an array
    nums = re.findall("(-?[0-9]+)",data)

    match x.group():
        case "at":
            return [int(nums[0]), int(nums[1])]
        case "between":
            newPoint = points[1]
            temp = searchFor(newPoint)
            newPoint2 = points[2]
            temp2 = searchFor(newPoint2)
            result = [0,0]
            result[0] = int((temp[0] + temp2[0])/2)
            result[1] = int((temp[1] + temp2[1])/2)
            return result
        case "from":
            newPoint = points[1]
            temp = searchFor(newPoint)
            temp2 = [int(nums[0]),int(nums[1])]
            result = [0,0]
            result[0] = temp[0] + temp2[0]
            result[1] = temp[1] + temp2[1]
            return result


file = open("day7-input")
rows = []
for line in file:
    rows.append(line.rstrip('\n'))
file.close()

"""
rows = [
"A is at 10606,13707",
"B is +17,-161 from A",
"C is -91,+60 from D",
"E is at 10379,13888",
"G is +0,-0 from H",
"SHOVEL is between F and C",
"F is at 9960,13817",
"D is between E and B"]
"""

print(searchFor("SHOVEL"))
