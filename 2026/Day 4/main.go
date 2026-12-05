package main

import (
	"bufio"
	"fmt"
	"log"
	"os"
	"strings"
)

func readInput(path string) ([]string, error) {
	file, err := os.Open(path)
	if err != nil {
		return nil, err
	}
	defer file.Close()

	var barcodes []string
	scanner := bufio.NewScanner(file)
	for line := 1; scanner.Scan(); line++ {
		barcode := strings.TrimSpace(scanner.Text())
		if barcode == "" {
			return nil, fmt.Errorf("line %d: empty barcode", line)
		}
		for _, color := range barcode {
			if !strings.ContainsRune("roygbv?", color) {
				return nil, fmt.Errorf("line %d: invalid barcode color %q", line, color)
			}
		}
		barcodes = append(barcodes, barcode)
	}
	if err := scanner.Err(); err != nil {
		return nil, fmt.Errorf("reading input: %w", err)
	}
	return barcodes, nil
}

func main() {
	path := "Input.txt"
	if len(os.Args) > 1 {
		path = os.Args[1]
	}

	barcodes, err := readInput(path)
	if err != nil {
		log.Fatal(err)
	}

	fmt.Println("Part 1:", totalInstructions(barcodes))
	fmt.Println("Part 2:", minimumInstructions(joinBarcodes(barcodes)))
}

func totalInstructions(barcodes []string) int {
	total := 0
	for _, barcode := range barcodes {
		total += minimumInstructions(barcode)
	}
	return total
}

func joinBarcodes(barcodes []string) string {
	return strings.Join(barcodes, "")
}

func minimumInstructions(barcode string) int {
	colors := []rune(barcode)

	for instructions := 1; instructions <= len(colors); instructions++ {
		repeatingColors := make([]rune, instructions)
		valid := true

		for i, color := range colors {
			if color == '?' {
				continue
			}

			position := i % instructions
			if repeatingColors[position] == 0 {
				repeatingColors[position] = color
			} else if repeatingColors[position] != color {
				valid = false
				break
			}
		}

		if valid {
			return instructions
		}
	}

	return len(colors)
}
