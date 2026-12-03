package main

import (
	"strings"
	"testing"
)

func testGrid(input string) Grid {
	g := Grid{}
	for _, line := range strings.Split(input, "\n") {
		row := []rune(line)
		g.Cells = append(g.Cells, row)
		var trees []int
		for c, cell := range row {
			if cell == '#' {
				trees = append(trees, c)
			}
		}
		g.Trees = append(g.Trees, trees)
	}
	g.Rows = len(g.Cells)
	g.Cols = len(g.Cells[0])
	return g
}

func TestCountAllSquares(t *testing.T) {
	tests := []struct {
		name  string
		input string
		want  int
	}{
		{"axis aligned", "#...#\n.....\n.....\n.....\n#...#", 1},
		{"rotated", ".#...\n....#\n.....\n#....\n...#.", 1},
		{"diamond", "..#..\n.....\n#...#\n.....\n..#..", 1},
		{"wide rotation", "....#..\n.......\n#......\n.......\n......#\n.......\n..#....", 1},
		{"six axis aligned", "#..#..#\n.......\n.......\n#..#..#\n.......\n.......\n#..#..#", 6},
		{"six rotated", "..#....\n....#..\n.#....#\n...#...\n#....#.\n..#....\n....#..", 6},
		{"five mixed", "#.###\n.##.#\n##.##\n.#.#.\n.##.#", 5},
		{"dense", "#######\n#######\n#######\n#######\n#######\n#######\n#######", 196},
		{"no square", "###\n...", 0},
	}
	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			if got := testGrid(tt.input).CountAllSquares(); got != tt.want {
				t.Errorf("CountAllSquares() = %d, want %d", got, tt.want)
			}
		})
	}
}

func TestCountSquaresPart1(t *testing.T) {
	g := testGrid("#####\n#####\n#####\n#####\n#####")
	if got := g.CountSquares(axisAlignedCorners); got != 30 {
		t.Errorf("CountSquares() = %d, want 30", got)
	}
}
