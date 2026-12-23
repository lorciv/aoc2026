#!/bin/sh

sort | uniq -c | sort -nr | head -3 | {
    PROD=1
    while read COUNT ID
    do
        PROD=$((PROD*ID))
    done
    echo $PROD
}

# braces are necessary to keep var PROD in the same subshell as the while loop
