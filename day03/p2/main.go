package main

import (
	"bufio"
	"fmt"
	"os"
	"strings"
)

func max(a, b int) int {
	if a > b {
		return a
	}
	return b
}

func main() {
	var (
		grid [][]string
		size int
	)

	scan := bufio.NewScanner(os.Stdin)
	for scan.Scan() {
		line := scan.Text()
		row := strings.Split(line, "")
		grid = append(grid, row)
	}
	size = len(grid)

	squares := 0
	for i := 0; i < size-1; i++ {
		for j := 0; j < size-1; j++ {
			for d := 1; d < size-max(i, j); d++ {
				for s := 0; s < d; s++ {
					c1 := grid[i][j+s]
					c2 := grid[i+s][j+d]
					c3 := grid[i+d][j+d-s]
					c4 := grid[i+d-s][j]
					// fmt.Printf("(%d, %d) d %d s %d -> %s %s %s %s\n", i, j, d, s, c1, c2, c3, c4)
					if c1 == "#" && c2 == "#" && c3 == "#" && c4 == "#" {
						squares++
					}
				}
			}
		}
	}
	fmt.Println(squares)
}
