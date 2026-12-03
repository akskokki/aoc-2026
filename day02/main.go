package main

import (
	"bufio"
	"fmt"
	"io"
	"os"
	"strings"
)

const cycle = "roygbv"

var furthestFirst = [...]int{0, 5, 4, 3, 2, 1}

func main() {
	file, err := os.Open("day02/input.txt")
	if err != nil {
		panic(err)
	}
	defer file.Close()

	targets := parse(file)
	fmt.Println(totalDistance(targets))
	fmt.Println(rearrangedTotalDistance(targets))
}

func parse(input io.Reader) []int {
	var targets []int

	scanner := bufio.NewScanner(input)
	scanner.Split(bufio.ScanRunes)
	for scanner.Scan() {
		target := strings.Index(cycle, scanner.Text())
		if target == -1 {
			continue
		}
		targets = append(targets, target)
	}
	if err := scanner.Err(); err != nil {
		panic(err)
	}

	return targets
}

func totalDistance(targets []int) int {
	position := 0
	total := 0

	for _, target := range targets {
		total += distance(position, target)
		position = target
	}

	return total
}

func rearrangedTotalDistance(targets []int) int {
	var counts [len(cycle)]int
	for _, target := range targets {
		counts[target]++
	}

	position := 0
	total := 0

	for _, target := range furthestFirst {
		if counts[target] == 0 {
			continue
		}
		total += distance(position, target) + len(cycle)*(counts[target]-1)
		position = target
	}

	return total
}

// For comparison: builds the rearranged program and measures it with part 1.
func rearrangedTotalDistanceBySlice(targets []int) int {
	var counts [len(cycle)]int
	for _, target := range targets {
		counts[target]++
	}

	rearranged := make([]int, 0, len(targets))
	for _, target := range furthestFirst {
		for range counts[target] {
			rearranged = append(rearranged, target)
		}
	}

	return totalDistance(rearranged)
}

func distance(from, to int) int {
	return (to-from+len(cycle)-1)%len(cycle) + 1
}
