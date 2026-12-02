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
		total += distance(position, value)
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

	position := 0
	total := 0

	for _, value := range [6]int{0, 5, 4, 3, 2, 1} {
		if counts[value] == 0 {
			continue
		}
		total += distance(position, value) + 6*(counts[value]-1)
		position = value
	}

	return total
}

func distance(from, to int) int {
	return (to-from+5)%6 + 1
}
