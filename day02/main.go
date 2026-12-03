package main

import (
	"bufio"
	"fmt"
	"io"
	"os"
)

var values = map[string]int{
	"r": 0,
	"o": 1,
	"y": 2,
	"g": 3,
	"b": 4,
	"v": 5,
}

func main() {
	file, err := os.Open("day02/input.txt")
	if err != nil {
		panic(err)
	}
	defer file.Close()

	program := parse(file)
	fmt.Println(totalDistance(program))
	fmt.Println(rearrangedTotalDistance(program))
}

func parse(input io.Reader) []int {
	var program []int

	scanner := bufio.NewScanner(input)
	scanner.Split(bufio.ScanRunes)
	for scanner.Scan() {
		value, ok := values[scanner.Text()]
		if !ok {
			continue
		}
		program = append(program, value)
	}
	if err := scanner.Err(); err != nil {
		panic(err)
	}

	return program
}

func totalDistance(program []int) int {
	position := 0
	total := 0

	for _, value := range program {
		total += distance(position, value)
		position = value
	}

	return total
}

func rearrangedTotalDistance(program []int) int {
	var counts [6]int
	for _, value := range program {
		counts[value]++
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
