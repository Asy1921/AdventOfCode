package main

import (
	"fmt"
	"log"
	"os"
	"strconv"
	"strings"
)

func readInput(path string) ([]string, error) {
	data, err := os.ReadFile(path)
	if err != nil {
		return nil, err
	}

	line := strings.TrimSpace(strings.ReplaceAll(string(data), "\r\n", "\n"))
	if line == "" {
		return nil, fmt.Errorf("input is empty")
	}

	buttons := make([]string, 0)
	for _, part := range strings.Fields(line) {
		part = strings.Trim(part, "[]")
		if part != "" {
			buttons = append(buttons, part)
		}
	}
	return buttons, nil
}

func parseNumber(value string) (int64, error) {
	number, err := strconv.ParseInt(value, 10, 64)
	if err != nil {
		return 0, fmt.Errorf("invalid number %q: %w", value, err)
	}
	return number, nil
}

func applyButton(value int64, button string) (int64, error) {
	switch {
	case button == "oct":
		octal := strconv.FormatInt(value, 8)
		return parseNumber(octal)
	case button == "bksp":
		text := strconv.FormatInt(value, 10)
		if len(text) <= 1 {
			return 0, nil
		}
		return parseNumber(text[:len(text)-1])
	case strings.HasPrefix(button, "*"):
		number, err := parseNumber(strings.TrimPrefix(button, "*"))
		if err != nil {
			return 0, err
		}
		return value * number, nil
	case strings.HasPrefix(button, "/"):
		number, err := parseNumber(strings.TrimPrefix(button, "/"))
		if err != nil {
			return 0, err
		}
		if number == 0 {
			return 0, fmt.Errorf("cannot divide by zero")
		}
		return value / number, nil
	case strings.Contains(button, "->"):
		parts := strings.Split(button, "->")
		if len(parts) != 2 {
			return 0, fmt.Errorf("invalid replacement button %q", button)
		}
		text := strings.ReplaceAll(strconv.FormatInt(value, 10), parts[0], parts[1])
		return parseNumber(text)
	default:
		number, err := parseNumber(button)
		if err != nil {
			return 0, err
		}
		if value == 0 {
			return number, nil
		}
		return parseNumber(strconv.FormatInt(value, 10) + button)
	}
}

func reachableValues(buttons []string) (map[int64]bool, error) {
	reachable := map[int64]bool{0: true}
	current := map[int64]bool{0: true}

	for press := 1; press <= 3; press++ {
		next := make(map[int64]bool)
		for value := range current {
			for _, button := range buttons {
				result, err := applyButton(value, button)
				if err != nil {
					return nil, err
				}
				next[result] = true
				reachable[result] = true
			}
		}
		current = next
	}

	return reachable, nil
}

func main() {
	path := "Input.txt"
	if len(os.Args) > 1 {
		path = os.Args[1]
	}

	buttons, err := readInput(path)
	if err != nil {
		log.Fatal(err)
	}

	results, err := backtrackAllPossibleCombinations(0, buttons, nil)
	if err != nil {
		log.Fatal(err)
	}
	fmt.Println("All possible combinations:")
	sum := 0
	for result := range results {
		fmt.Println(result)
		sum += result
	}
	fmt.Println("Sum of all results:", sum)
}

func PerformOperation(num int, operation string) (int, error) {
	button := strings.Trim(operation, "[]")
	initValue := num
	// First figure out which type of operation it is
	// Possible operations:
	// "oct" - convert to octal
	// "bksp" - backspace (remove last digit)
	// "*N" - multiply by N
	// "/N" - divide by N
	// "X->Y" - replace all occurrences of X with Y
	// a number - append the number to the current value
	switch {
	case button == "oct":
		octal := strconv.FormatInt(int64(num), 8)
		result, err := strconv.ParseInt(octal, 10, 64)
		if err != nil {
			return 0, err
		}
		if result > 9999 {
			result = int64(initValue)
		}
		return int(result), nil
	case button == "bksp":
		text := strconv.Itoa(num)
		if len(text) <= 1 {
			return 0, nil
		}
		result, err := strconv.ParseInt(text[:len(text)-1], 10, 64)
		if err != nil {
			return 0, err
		}
		return int(result), nil
	case strings.HasPrefix(button, "*"):
		number, err := strconv.Atoi(strings.TrimPrefix(button, "*"))
		if err != nil {
			return 0, err
		}
		result := num * number
		if result > 9999 {
			result = (initValue)
		}
		return result, nil
	case strings.HasPrefix(button, "/"):
		number, err := strconv.Atoi(strings.TrimPrefix(button, "/"))
		if err != nil {
			return 0, err
		}
		if number == 0 {
			return 0, fmt.Errorf("cannot divide by zero")
		}
		return num / number, nil
	case strings.Contains(operation, "->"):
		parts := strings.Split(operation, "->")
		if len(parts) != 2 {
			return 0, fmt.Errorf("invalid replacement operation %q", operation)
		}
		text := strings.ReplaceAll(strconv.Itoa(num), parts[0], parts[1])
		result, err := strconv.Atoi(text)
		if err != nil {
			return 0, err
		}
		if result > 9999 {
			result = initValue
		}
		return result, nil
	// Default case being just append the number to the current value
	case true:
		text := strconv.Itoa(num) + button
		result, err := strconv.Atoi(text)
		if err != nil {
			return 0, err
		}
		if result > 9999 {
			result = initValue
		}
		return result, nil
	}
	return 0, fmt.Errorf("unsupported operation %q", operation)
}

func backtrackAllPossibleCombinations(num int, buttons []string, results map[int]struct{}) (map[int]struct{}, error) {
	if results == nil {
		results = make(map[int]struct{})
	}

	if _, visited := results[num]; visited {
		return results, nil
	}
	results[num] = struct{}{}

	for _, button := range buttons {
		nextNum, err := PerformOperation(num, button)
		if err != nil {
			return nil, err
		}

		_, err = backtrackAllPossibleCombinations(nextNum, buttons, results)
		if err != nil {
			return nil, err
		}
	}

	return results, nil
}
