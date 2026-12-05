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

	rows, n := readTrees(file)

	fmt.Println(countSquares(rows, n))
}

// readTrees returns, for each row that has at least one tree, the column
// indices of its trees, along with the length of a row.
func readTrees(input io.Reader) ([][]int, int) {
	var rows [][]int
	n := 0

	scanner := bufio.NewScanner(input)
	for scanner.Scan() {
		line := scanner.Text()
		n = len(line)

		var trees []int
		for i, c := range line {
			if c == '#' {
				trees = append(trees, i)
			}
		}
		if len(trees) > 0 {
			rows = append(rows, trees)
		}
	}
	if err := scanner.Err(); err != nil {
		panic(err)
	}

	// debug
	fmt.Println("rows:", rows)
	fmt.Println("n:", n)

	return rows, n
}

func countSquares(rows [][]int, n int) int {
	corners := make([][]int, n)
	for i := range corners {
		corners[i] = make([]int, n)
	}

	for _, trees := range rows {
		for i := range trees {
			for j := i + 1; j < len(trees); j++ {
				corners[trees[i]][trees[j]]++
			}
		}
	}

	total := 0
	for x := range n {
		for y := x + 1; y < n; y++ {
			if corners[x][y] >= 2 {
				total += sumBelow(corners[x][y])
			}
		}
	}

	// debug
	fmt.Println("corners:")
	for _, row := range corners {
		fmt.Println(row)
	}

	return total
}

// sumBelow returns 1 + 2 + ... + (v-1).
func sumBelow(v int) int {
	sum := 0
	for i := 1; i < v; i++ {
		sum += i
	}
	return sum
}
