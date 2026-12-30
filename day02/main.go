package main

import (
	"bufio"
	"fmt"
	"log"
	"os"
)

const waypoints = "roygbv"

func travel(program string) int {
	pos := 0
	totalDistance := 0

	for len(program) > 0 {
		instr := string(program[0])
		program = program[1:]

		dist := 0
		for {
			pos = (pos + 1) % len(waypoints)
			dist++
			if string(waypoints[pos]) == instr {
				break
			}
		}
		totalDistance += dist
	}

	return totalDistance
}

func main() {
	var program string
	scan := bufio.NewScanner(os.Stdin)
	for scan.Scan() {
		program = scan.Text()
		distance := travel(program)
		fmt.Println(distance)
	}
	if err := scan.Err(); err != nil {
		log.Fatal(err)
	}

	// obbvb 16
	// roygbv 11
	// vbgyor 30
	// vvvvvv 35
}
