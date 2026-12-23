package main

import (
	"bufio"
	"fmt"
	"log"
	"os"
	"sort"
	"strconv"
)

func main() {
	counters := make(map[int]int)

	scan := bufio.NewScanner(os.Stdin)
	for scan.Scan() {
		id, _ := strconv.Atoi(scan.Text())
		counters[id]++
	}
	if err := scan.Err(); err != nil {
		log.Fatal(err)
	}

	type pair struct {
		id    int
		count int
	}

	var pairs []pair
	for k, v := range counters {
		pairs = append(pairs, pair{id: k, count: v})
	}
	sort.Slice(pairs, func(i, j int) bool { return pairs[i].count > pairs[j].count })

	product := 1
	for i := range 3 {
		product *= pairs[i].id
	}
	fmt.Println(product)
}
