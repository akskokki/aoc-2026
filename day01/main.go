package main

import (
	"bufio"
	"fmt"
	"math"
	"os"
	"strconv"
)

func main() {
	file, err := os.Open("day01/input.txt")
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

	fmt.Println(id1 * id2 * id3)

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

	fmt.Println(lowID1 * lowID2 * lowID3)
}
