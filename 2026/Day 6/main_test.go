package main

import "testing"

func TestExample(t *testing.T) {
	buttons := []string{"9", "*9", "/2", "1->9", "oct", "bksp"}
	reachable, err := reachableValues(buttons)
	if err != nil {
		t.Fatal(err)
	}

	total := int64(0)
	for value := range reachable {
		total += value
	}
	if total != 4268 {
		t.Fatalf("sum = %d, want 4268", total)
	}
}

func TestPartTwoExample(t *testing.T) {
	buttons := []string{"9", "*9", "/2", "1->9", "oct", "bksp"}
	results, err := backtrackAllPossibleCombinations(0, buttons, nil)
	if err != nil {
		t.Fatal(err)
	}

	sum := 0
	for value := range results {
		sum += value
	}
	if sum != 35332647 {
		t.Errorf("sum = %d, want 35332647", sum)
	}
}

func TestReplacementExceedsScreenLimit(t *testing.T) {
	got, err := PerformOperation(1111, "1->99")
	if err != nil {
		t.Fatal(err)
	}
	if got != 1111 {
		t.Errorf("PerformOperation(1111, 1->99) = %d, want 1111", got)
	}
}
