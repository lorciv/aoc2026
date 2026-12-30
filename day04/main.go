package main

import (
	"bufio"
	"errors"
	"fmt"
	"log"
	"os"
)

func instructions(barcode string) (string, error) {
	queue := []string{"r", "o", "y", "g", "b", "v"}
	for len(queue) > 0 {
		var cur string
		cur, queue = queue[0], queue[1:]

		matched := 0
		for i := 0; i < len(barcode); i++ {
			if string(barcode[i]) != "?" && barcode[i] != cur[i%len(cur)] {
				break
			}
			matched++
		}
		if matched < len(cur) {
			continue
		}
		if matched == len(barcode) {
			return cur, nil
		}

		for _, c := range []string{"r", "o", "y", "g", "b", "v"} {
			queue = append(queue, cur+c)
		}
	}
	return "", errors.New("could not find print instructions")
}

func main() {
	total := 0

	scan := bufio.NewScanner(os.Stdin)
	for scan.Scan() {
		barcode := scan.Text()

		t, err := instructions(barcode)
		if err != nil {
			log.Fatal(err)
		}

		fmt.Println(barcode, "->", t, len(t))
		total += len(t)
	}
	if err := scan.Err(); err != nil {
		log.Fatal(err)
	}

	fmt.Println("total:", total)
}
