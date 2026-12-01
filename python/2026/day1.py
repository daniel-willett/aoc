#!/usr/bin/python3

def mostCommon(arr):
    return max(arr, key=arr.count)

file = open("day1-input")
rows = []
for line in file:
    rows.append(int(line.rstrip('\n')))
file.close()

total=1
for i in range(3):
    n = mostCommon(rows)
    total *= n
    while True:
        try:
            rows.remove(n)
        except:
            break


print(total)
