package main

import (
	"bufio"
	"fmt"
	"os"
)

type Point struct{ R, C int }

type Grid struct {
	Cells [][]rune
	Rows  int
	Cols  int
	// Trees holds, per row, the column indices of every '#'. Used to skip empty ground quickly.
	Trees [][]int
}

func readInput(path string) Grid {
	data, err := os.Open(path)
	if err != nil {
		fmt.Println("File reading error", err)
		os.Exit(1)
	}
	defer data.Close()

	g := Grid{}
	scanner := bufio.NewScanner(data)
	for scanner.Scan() {
		s := scanner.Text()
		if len(s) == 0 {
			continue
		}
		row := []rune(s)
		g.Cells = append(g.Cells, row)
		cols := make([]int, 0)
		for c, ch := range row {
			if ch == '#' {
				cols = append(cols, c)
			}
		}
		g.Trees = append(g.Trees, cols)
	}
	g.Rows = len(g.Cells)
	if g.Rows > 0 {
		g.Cols = len(g.Cells[0])
	}
	return g
}

func (g Grid) IsTree(p Point) bool {
	if p.R < 0 || p.R >= g.Rows || p.C < 0 || p.C >= g.Cols {
		return false
	}
	return g.Cells[p.R][p.C] == '#'
}

func (g Grid) AllTrees(pts []Point) bool {
	for _, p := range pts {
		if !g.IsTree(p) {
			return false
		}
	}
	return true
}

// CornerFunc returns the remaining corners of a square given its anchor tree
// and a second tree on the same row, offset by d columns. Returning nil means
// no square can be formed for this pair.
type CornerFunc func(anchor Point, d int) []Point

// axisAlignedCorners treats (anchor, anchor+d) as the top edge of a square.
func axisAlignedCorners(anchor Point, d int) []Point {
	return []Point{
		{anchor.R + d, anchor.C},
		{anchor.R + d, anchor.C + d},
	}
}

// CountSquares anchors on pairs of trees in the same row and asks corners for
// the rest of the square. Each square is counted once because it has exactly
// one top edge and we only ever look downward.
func (g Grid) CountSquares(corners CornerFunc) int {
	count := 0
	for r := 0; r < g.Rows; r++ {
		cols := g.Trees[r]
		for i := 0; i < len(cols); i++ {
			for j := i + 1; j < len(cols); j++ {
				anchor := Point{r, cols[i]}
				d := cols[j] - cols[i]
				rest := corners(anchor, d)
				if rest != nil && g.AllTrees(rest) {
					count++
				}
			}
		}
	}
	return count
}

// CountAllSquares uses the topmost corner and the adjacent corner to its right.
// For an axis-aligned square, the top-left corner is used as the anchor.
func (g Grid) CountAllSquares() int {
	count := 0
	for r, cols := range g.Trees {
		for _, c := range cols {
			for nextR := r; nextR < g.Rows; nextR++ {
				dr := nextR - r
				for _, nextC := range g.Trees[nextR] {
					dc := nextC - c
					if dc <= 0 {
						continue
					}
					if g.IsTree(Point{r + dc, c - dr}) &&
						g.IsTree(Point{nextR + dc, nextC - dr}) {
						count++
					}
				}
			}
		}
	}
	return count
}

func main() {
	path := "./Input.txt"
	if len(os.Args) > 1 {
		path = os.Args[1]
	}
	g := readInput(path)
	fmt.Println("Rows:", g.Rows, "Cols:", g.Cols)
	fmt.Println("Part 1:", g.CountSquares(axisAlignedCorners))
	fmt.Println("Part 2:", g.CountAllSquares())
}
