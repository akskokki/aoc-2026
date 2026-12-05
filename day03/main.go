package main

import (
	"bufio"
	"fmt"
	"io"
	"os"
)

func main() {
	file, err := os.Open("day03/input.txt")
	if err != nil {
		panic(err)
	}
	defer file.Close()

	rows, grid := readTrees(file)

	fmt.Println(countSquares(rows, grid))
	fmt.Println(countRotatedSquares(rows, grid))
}

// readTrees returns two views of the map: for each row, the column indices
// of its trees (empty for rows with none), and a grid where grid[y][x] is
// true if there is a tree at column x of row y.
func readTrees(input io.Reader) ([][]int, [][]bool) {
	var rows [][]int
	var grid [][]bool

	scanner := bufio.NewScanner(input)
	for scanner.Scan() {
		line := scanner.Text()

		var trees []int
		gridRow := make([]bool, len(line))
		for i, c := range line {
			if c == '#' {
				trees = append(trees, i)
				gridRow[i] = true
			}
		}
		rows = append(rows, trees)
		grid = append(grid, gridRow)
	}
	if err := scanner.Err(); err != nil {
		panic(err)
	}

	return rows, grid
}

func countSquares(rows [][]int, grid [][]bool) int {
	count := 0

	for y := 0; y < len(rows)-1; y++ {
		trees := rows[y]
		for i := range trees {
			for j := i + 1; j < len(trees); j++ {
				side := trees[j] - trees[i]
				if y+side >= len(rows) {
					break
				}
				if grid[y+side][trees[i]] && grid[y+side][trees[j]] {
					count++
				}
			}
		}
	}

	return count
}

func countRotatedSquares(rows [][]int, grid [][]bool) int {
	count := 0

	for y1 := 0; y1 < len(rows)-1; y1++ {
		for _, x1 := range rows[y1] {
			for y2 := y1; y2 < len(rows) && y2-y1 <= x1; y2++ {
				for _, x2 := range rows[y2] {
					if x2 <= x1 {
						continue
					}

					dx := x2 - x1
					if y2+dx >= len(grid) {
						break
					}

					dy := y2 - y1

					ya, xa := y1+dx, x1-dy
					yb, xb := y2+dx, x2-dy

					if grid[ya][xa] && grid[yb][xb] {
						count++
					}
				}
			}
		}
	}

	return count
}
