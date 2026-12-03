package main

import (
	"bufio"
	"fmt"
	"log"
	"os"
	"strconv"
	"strings"
)

func readInput(path string) ([]int, map[int]int, error) {
	file, err := os.Open(path)
	if err != nil {
		return nil, nil, err
	}
	defer file.Close()

	var ids []int
	scanner := bufio.NewScanner(file)
	// Make a count dictionary to track occurrences of each ID
	counts := make(map[int]int)
	for line := 1; scanner.Scan(); line++ {
		id, err := strconv.Atoi(strings.TrimSpace(scanner.Text()))
		if err != nil {
			return nil, nil, fmt.Errorf("line %d: %w", line, err)
		}
		ids = append(ids, id)
		counts[id]++
	}
	if err := scanner.Err(); err != nil {
		return nil, nil, fmt.Errorf("reading input: %w", err)
	}
	return ids, counts, nil
}

func main() {
	path := "Input.txt"
	if len(os.Args) > 1 {
		path = os.Args[1]
	}

	ids, counts, err := readInput(path)
	if err != nil {
		log.Fatal(err)
	}
	fmt.Println("IDs read:", len(ids))
	fmt.Println("ID counts:", counts)
	// Find the top 3 ids with most counts from the count dictionary
	// Also find 3 ids least common from the count dictionary
	leastIDs := make([]int, 0, 3)
	for id, count := range counts {
		if len(leastIDs) < 3 {
			leastIDs = append(leastIDs, id)
			continue
		}
		// Find the maximum count in leastIDs
		maxIdx := 0
		for i := 1; i < 3; i++ {
			if counts[leastIDs[i]] > counts[leastIDs[maxIdx]] {
				maxIdx = i
			}
		}
		if count < counts[leastIDs[maxIdx]] {
			leastIDs[maxIdx] = id
		}
	}
	fmt.Println("Least 3 IDs:", leastIDs)
	//Multiply the least 3 ids and print the result
	leastProduct := 1
	for _, id := range leastIDs {
		leastProduct *= id
	}
	fmt.Println("Product of least 3 counts:", leastProduct)
	topIDs := make([]int, 0, 3)
	for id, count := range counts {
		if len(topIDs) < 3 {
			topIDs = append(topIDs, id)
			continue
		}
		// Find the minimum count in topIDs
		minIdx := 0
		for i := 1; i < 3; i++ {
			if counts[topIDs[i]] < counts[topIDs[minIdx]] {
				minIdx = i
			}
		}
		if count > counts[topIDs[minIdx]] {
			topIDs[minIdx] = id
		}
	}
	fmt.Println("Top 3 IDs:", topIDs)

	//Multiply the top 3 ids and print the result
	product := 1
	for _, id := range topIDs {
		product *= id
	}

	fmt.Println("Product of top 3 counts:", product)
}
