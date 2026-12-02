package main

import (
	"bufio"
	"fmt"
	"io"
	"os"
)

func main() {
	file, err := os.Open("day02/input.txt")
	if err != nil {
		panic(err)
	}
	defer file.Close()

	fmt.Println(rearrangedTotalDistance(file))
}

func totalDistance(input io.Reader) int {
	values := map[string]int{
		"r": 0,
		"o": 1,
		"y": 2,
		"g": 3,
		"b": 4,
		"v": 5,
	}

	position := 0
	total := 0

	scanner := bufio.NewScanner(input)
	scanner.Split(bufio.ScanRunes)
	for scanner.Scan() {
		value, ok := values[scanner.Text()]
		if !ok {
			continue
		}
		distance := (value-position+5)%6 + 1
		total += distance
		position = value
	}
	if err := scanner.Err(); err != nil {
		panic(err)
	}

	return total
}

func rearrangedTotalDistance(input io.Reader) int {
	values := map[string]int{
		"r": 0,
		"o": 1,
		"y": 2,
		"g": 3,
		"b": 4,
		"v": 5,
	}

	var counts [6]int

	scanner := bufio.NewScanner(input)
	scanner.Split(bufio.ScanRunes)
	for scanner.Scan() {
		value, ok := values[scanner.Text()]
		if !ok {
			continue
		}
		counts[value]++
	}
	if err := scanner.Err(); err != nil {
		panic(err)
	}

	position := 6
	total := 0

	total += 6 * counts[0]

	for value := 5; value >= 1; value-- {
		if counts[value] == 0 {
			continue
		}
		total += 6 * (counts[value] - 1)
		total += value - position + 6
		position = value
	}

	return total
}
