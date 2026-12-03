package main

import "testing"

func TestRearrangedDistance(t *testing.T) {
	colorMap := map[rune]int{'r': 1, 'o': 2, 'y': 3, 'g': 4, 'b': 5, 'v': 6}
	tests := []struct {
		program string
		want    int
	}{
		{"rybryb", 32},
		{"vrvbvg", 33},
		{"groovyyoyo", 55},
		{"roygbvroygbvroygbv", 103},
		{"", 0},
		{"r", 6},
		{"o", 1},
		{"v", 5},
	}
	for _, tt := range tests {
		t.Run(tt.program, func(t *testing.T) {
			got, err := rearrangedDistance(tt.program, colorMap)
			if err != nil {
				t.Fatal(err)
			}
			if got != tt.want {
				t.Errorf("rearrangedDistance(%q) = %d, want %d", tt.program, got, tt.want)
			}
		})
	}
}

func TestRearrangedDistanceInvalidColor(t *testing.T) {
	colorMap := map[rune]int{'r': 1}
	if _, err := rearrangedDistance("rx", colorMap); err == nil {
		t.Fatal("expected an error for an invalid color")
	}
}
