#!/usr/bin/python3

def numOfSquares(x,y):
    if rows[y][x]==".":
        return 0
    #else...
    total = 0

    xPrimeLB = max(-x,-y)
    xPrimeUB = min(len(rows[0])-x,len(rows)-y)
    print(xPrimeLB)
    print(xPrimeUB)

    yPrimeLB = max(x+1-len(rows[0]),-y,0)
    yPrimeUB = min(x+1,len(rows)-y)
    print(yPrimeLB)
    print(yPrimeUB)

    for xPrime in range(xPrimeLB,xPrimeUB):
        for yPrime in range(yPrimeLB,yPrimeUB):
            if xPrime==0 and yPrime==0:
                continue
            try:
                points = [rows[y][x],rows[y+yPrime][x+xPrime],rows[y+xPrime][x-yPrime],rows[y+xPrime+yPrime][x+(xPrime-yPrime)]]
            except:
                #print("Error!")
                #print(xPrime)
                #print(yPrime)
                continue
            if points==["#","#","#","#"]:
                total+=1
                print("Match")
                print(xPrime)
                print(yPrime)
    return total


file = open("day3-input")
rows = []
for line in file:
    rows.append(line.rstrip('\n'))
file.close()

"""
rows=["#...#",
      ".....",
      ".....",
      ".....",
      "#...#"]

rows=[".#.",
      "#.#",
      ".#."]

rows = [".#...",
"....#",
".....",
"#....",
"...#."]
"""

rows=[
        "#..#..#",
        ".......",
        ".......",
        "#..#..#",
        ".......",
        ".......",
        "#..#..#"]

print(numOfSquares(3,0))
#print(numOfSquares(4,0))
#print(numOfSquares(0,4))
#print(numOfSquares(4,4))

"""
total=0
for y in range(len(rows)):
    for x in range(len(rows[0])):
        total += numOfSquares(x,y)

print(total)
"""
"""
.#...
....#
.....
#....
...#.

rows[0][1]  origin
rows[1][4]  across 3, down 1
rows[3][0]  across -1, down 3
rows[4][3]  across 2, down 4

rows[0][0]  origin
rows[1][3]  across 3, down 1
rows[3][-1] across -1, down 3
rows[4][2]  across 2, down 4

guess:
(x,y)
(x+x',y+y')
(x-y',y+x')
(x+(x'-y'),y+x'+y')

test?

..#..
.....
#...#
.....
..#..

rows[0][2]  origin
rows[2][0]  across -2, down 2
rows[2][4]  across 2, down 2
rows[4][2]  across 0, down 4 

rows[0][0]  origin
rows[2][-2]  across -2, down 2
rows[2][2]  across 2, down 2
rows[4][0]  across 0, down 4


ok so given pos (x,y) how far can x' and y' be?
(x+x',y+y') we have 0<=x+x'<len(arr[0]) and 0<=y+y'<len(arr)
                    -x<=x'<len(arr[0])-x and -y<=y'<len(arr)-y

(x-y',y+x') we have 0<=x-y'<len(arr[0]) and 0<=y+x'<len(arr)
                    x+1-len(arr[0])<=y'<x+1 and -y<=x'<len(arr)-y

(x+(x'-y'),y+x'+y') we have 0<=x+(x'-y')<len(arr[0]) and 0<=y+x'+y'<len(arr)

So we get
max(-x,-y)<=x'<min(len(arr[0])-x,len(arr)-y)
max(x+1-len(arr[0]),-y)<=y'<min(x+1,len(arr)-y)
"""
