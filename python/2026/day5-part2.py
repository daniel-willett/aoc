#!/usr/bin/python3

from itertools import product

def applyOpperation(n, op):
    #print(n)
    #print(op)
    result = ""
    match op[0]:
        case "*":
            result = str(int(n)*int(op[1]))
        case "/":
            result = str(int(int(n)/int(op[1])))
        case "o":
            result = format(int(n),'o')
        case "b":
            if len(n)==1:
                result = "0"
            else:
                result = n[:len(n)-1]
        case _:
            if len(op)==1:
                if n=="0":
                    result = op[0]
                else:
                    result = n + op[0]
            else:
                result = n.replace(op[0],op[3])
    if len(result)>4:
        return n
    else:
        return result

file = open("day5-input")
puzzleInput = ""
for line in file:
    puzzleInput = line.rstrip('\n')
file.close()


#puzzleInput = "[9] [*9] [/2] [1->9] [oct] [bksp]"
rows = puzzleInput.replace("[","").replace("]","").split(" ")
print(rows)

finalNs = set()

for numOfOps in range(1,10+1):
    opsList = product("012345678", repeat=numOfOps)
    for opSeq in opsList:
        #print(opSeq)
        #print("New Sequence")
        n = "0"
        for index in range(numOfOps):
            #print(index)
            n = applyOpperation(n, rows[int(opSeq[index])])
        #print(n)
        finalNs.add(int(n))

total = 0
for val in finalNs:
    total += val

print(total)

