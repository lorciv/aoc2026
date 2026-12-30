package main

import (
	"bufio"
	"fmt"
	"log"
	"os"
	"sort"
	"strings"
)

const waypoints = "roygbv"

func distance(pos int, target string) int {
	return 1 + strings.Index(waypoints[pos+1:]+waypoints, target)
}

func run(program string) (totalDistance int) {
	pos, totalDistance := 0, 0
	for len(program) > 0 {
		sortedProgram := []byte(program)
		sort.Slice(sortedProgram, func(i, j int) bool {
			return distance(pos, string(sortedProgram[i])) > distance(pos, string(sortedProgram[j]))
		})

		var instr string
		instr, program = string(sortedProgram[0]), string(sortedProgram)[1:]
		d := distance(pos, instr)
		totalDistance += d
		pos = (pos + d) % len(waypoints)
	}
	return totalDistance
}

func main() {
	scan := bufio.NewScanner(os.Stdin)
	for scan.Scan() {
		program := scan.Text()
		distance := run(program)
		fmt.Println(distance)
	}
	if err := scan.Err(); err != nil {
		log.Fatalf("could not read program: %s", err)
	}
}
