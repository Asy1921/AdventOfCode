package main

import (
	"fmt"
	"log"
	"os"
	"strings"
)

func readInput(path string) (string, error) {
	data, err := os.ReadFile(path)
	if err != nil {
		return "", err
	}
	return strings.TrimSpace(string(data)), nil
}

func rearrangedDistance(program string, colorMap map[rune]int) (int, error) {
	var counts [6]int
	for _, color := range program {
		position, ok := colorMap[color]
		if !ok || position < 1 || position > len(counts) {
			return 0, fmt.Errorf("invalid color %q", color)
		}
		counts[position-1]++
	}

	distance, current := 0, 0
	for range program {
		for step := len(counts); step >= 1; step-- {
			next := (current + step) % len(counts)
			if counts[next] > 0 {
				counts[next]--
				distance += step
				current = next
				break
			}
		}
	}
	return distance, nil
}

func main() {
	path := "Input.txt"
	if len(os.Args) > 1 {
		path = os.Args[1]
	}

	program, err := readInput(path)
	if err != nil {
		log.Fatal(err)
	}
	fmt.Println("Instructions read:", len(program))
	// Map roygbv to 1,2,3,4,5,6
	colorMap := map[rune]int{
		'r': 1,
		'o': 2,
		'y': 3,
		'g': 4,
		'b': 5,
		'v': 6,
	}

	distance := 0

	//Loop through each char in the program
	curr := 1 // Starts from r
	for _, c := range program {
		goTo, ok := colorMap[c]
		if !ok {
			log.Fatalf("invalid color %q", c)
		}
		if goTo < curr {
			distance += 6 - (curr - goTo)
		} else if goTo > curr {
			distance += goTo - curr
		} else {
			distance += 6
		}
		curr = goTo
	}
	fmt.Println("Total distance:", distance)

	part2, err := rearrangedDistance(program, colorMap)
	if err != nil {
		log.Fatal(err)
	}
	fmt.Println("Part 2 distance:", part2)
}
