package main

import (
	"bufio"
	"fmt"
	"math"
	"os"
	"strconv"
)

func main() {
	counts := readCounts("day01/input.txt")

	high, low := findSingleLoop(&counts)
	fmt.Println(high)
	fmt.Println(low)
}

func readCounts(path string) [1000]int {
	file, err := os.Open(path)
	if err != nil {
		panic(err)
	}
	defer file.Close()

	var counts [1000]int

	scanner := bufio.NewScanner(file)
	for scanner.Scan() {
		id, err := strconv.Atoi(scanner.Text())
		if err != nil {
			panic(err)
		}
		counts[id]++
	}
	if err := scanner.Err(); err != nil {
		panic(err)
	}

	return counts
}

// Before: one loop per result, each checking against the best value first.
func findTwoLoops(counts *[1000]int) (high, low int) {
	var count1, count2, count3 int
	var id1, id2, id3 int
	for id := 100; id < len(counts); id++ {
		count := counts[id]
		if count > count1 {
			count3, id3 = count2, id2
			count2, id2 = count1, id1
			count1, id1 = count, id
		} else if count > count2 {
			count3, id3 = count2, id2
			count2, id2 = count, id
		} else if count > count3 {
			count3, id3 = count, id
		}
	}

	lowCount1, lowCount2, lowCount3 := math.MaxInt, math.MaxInt, math.MaxInt
	var lowID1, lowID2, lowID3 int
	for id := 100; id < len(counts); id++ {
		count := counts[id]
		if count == 0 {
			continue
		}
		if count < lowCount1 {
			lowCount3, lowID3 = lowCount2, lowID2
			lowCount2, lowID2 = lowCount1, lowID1
			lowCount1, lowID1 = count, id
		} else if count < lowCount2 {
			lowCount3, lowID3 = lowCount2, lowID2
			lowCount2, lowID2 = count, id
		} else if count < lowCount3 {
			lowCount3, lowID3 = count, id
		}
	}

	return id1 * id2 * id3, lowID1 * lowID2 * lowID3
}

type entry struct {
	id, score int
}

// After: one loop for both results, checking against the worst kept value first.
func findSingleLoop(counts *[1000]int) (high, low int) {
	highest := [3]entry{{0, math.MinInt}, {0, math.MinInt}, {0, math.MinInt}}
	lowest := highest

	for id := 100; id < len(counts); id++ {
		count := counts[id]
		if count == 0 {
			continue
		}
		insert(&highest, id, count)
		insert(&lowest, id, -count)
	}

	return product(&highest), product(&lowest)
}

// insert puts the entry in its place if its score is among the three greatest.
func insert(top *[3]entry, id, score int) {
	if score <= top[2].score {
		return
	}
	if score <= top[1].score {
		top[2] = entry{id, score}
		return
	}
	top[2] = top[1]
	if score <= top[0].score {
		top[1] = entry{id, score}
		return
	}
	top[1] = top[0]
	top[0] = entry{id, score}
}

func product(top *[3]entry) int {
	return top[0].id * top[1].id * top[2].id
}
