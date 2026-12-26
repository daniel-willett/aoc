#!/usr/bin/python3

from itertools import product
import re

def padding(guess):
    paddedGuess = ""
    while len(paddedGuess)<20:
        paddedGuess += guess
    return paddedGuess


file = open("day4-input")
rows = []
for line in file:
    rows.append(line.rstrip('\n'))
file.close()

#rows = ["o???g?o?"]
#rows = ["???"]
#rows = ["rogo"]

"""
example:

o???g?o?

so we know we've got g's and o's
and we need to 'construct' some guess and then test it
i guess we could just brute force? something like
```
from itertools import product
for length in range(1,len(input)+1):
    arr = product("og",repeat=length)
    result = []
    for c in arr:
        result.append(''.join(c))
```
This should produce all the permutations.
Then we just need some way given a guess, how to match it against the input
The idea is in 2 parts:
    1) we know that the inputs aren't bigger than 20 length so we just have a function which repeates the guess until it's 20 length
    2) we use a regex match turning `?` to `.`
Then we do something like
```
import re
x = re.search(input, paddedGuess)
if x:
    break break
(probably need a while loop back at the begining length loop
"""

for i in range(len(rows)):
    rows[i] = rows[i].replace("?", ".")

colours = "roygbv"
total = 0

for pattern in rows:
    coloursSeen = ""
    for char in pattern:
        if char in colours and char not in coloursSeen:
            coloursSeen += char
    if coloursSeen=="":
        total += 1
        continue
    #print(coloursSeen)
    length = 1
    barcodeFound = False
    while length<=len(pattern) and barcodeFound==False:
        arr = product(coloursSeen,repeat=length)
        result = []
        for c in arr:
            #print(c)
            result.append(''.join(c))
        for guess in result:
            paddedGuess = padding(guess)
            x = re.search(pattern, paddedGuess)
            if x:
                #print(length)
                total += length
                barcodeFound = True
                break
        length+=1

print(total)
