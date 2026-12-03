package main

import (
	"bytes"
	"os"
	"testing"
)

// Three ways to count each color in the raw input, for comparison.

// What the solution does now: parse into a slice of targets, then count.
func countByParsing(data []byte) [len(cycle)]int {
	var counts [len(cycle)]int
	for _, target := range parse(bytes.NewReader(data)) {
		counts[target]++
	}
	return counts
}

// One pass over the raw bytes into a table indexed by byte value.
func countByByteTable(data []byte) [len(cycle)]int {
	var table [256]int
	for _, c := range data {
		table[c]++
	}

	var counts [len(cycle)]int
	for i := range len(cycle) {
		counts[i] = table[cycle[i]]
	}
	return counts
}

// One bytes.Count call per color.
func countByBytesCount(data []byte) [len(cycle)]int {
	var counts [len(cycle)]int
	for i := range len(cycle) {
		counts[i] = bytes.Count(data, []byte{cycle[i]})
	}
	return counts
}

func readInput(tb testing.TB) []byte {
	data, err := os.ReadFile("input.txt")
	if err != nil {
		tb.Fatal(err)
	}
	return data
}

var countMethods = []struct {
	name  string
	count func([]byte) [len(cycle)]int
}{
	{"parsing", countByParsing},
	{"byteTable", countByByteTable},
	{"bytesCount", countByBytesCount},
}

func TestCountMethodsAgree(t *testing.T) {
	data := readInput(t)
	want := countByParsing(data)
	for _, method := range countMethods {
		if got := method.count(data); got != want {
			t.Errorf("%s: got %v, want %v", method.name, got, want)
		}
	}
}

func BenchmarkCount(b *testing.B) {
	data := readInput(b)
	inputs := []struct {
		name string
		data []byte
	}{
		{"1x", data},
		{"1000x", bytes.Repeat(data, 1000)},
	}

	for _, input := range inputs {
		for _, method := range countMethods {
			b.Run(input.name+"/"+method.name, func(b *testing.B) {
				b.SetBytes(int64(len(input.data)))
				for b.Loop() {
					method.count(input.data)
				}
			})
		}
	}
}
