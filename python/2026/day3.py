#!/usr/bin/python3

def numOfSquares(x,y):
    if rows[y][x]==".":
        return 0
    #else...
    total = 0
    closestSide = min(len(rows)-y,len(rows[0])-x)
    for length in range(1,closestSide):
        points = [rows[y][x], rows[y+length][x], rows[y][x+length], rows[y+length][x+length]]
        if points==["#","#","#","#"]:
            total+=1
    return total


file = open("day3-input")
rows = []
for line in file:
    rows.append(line.rstrip('\n'))
file.close()

total=0
for y in range(len(rows)):
    for x in range(len(rows[0])):
        total += numOfSquares(x,y)

print(total)



