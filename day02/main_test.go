package main

import (
	"os"
	"strings"
	"testing"
)

func TestTotalDistance(t *testing.T) {
	examples := []struct {
		input string
		want  int
	}{
		{"obbvb", 16},
		{"roygbv", 11},
		{"vbgyor", 30},
		{"vvvvvv", 35},
	}

	for _, example := range examples {
		t.Run(example.input, func(t *testing.T) {
			got := totalDistance(parse(strings.NewReader(example.input)))
			if got != example.want {
				t.Errorf("got %d, want %d", got, example.want)
			}
		})
	}
}

func TestRearrangedTotalDistance(t *testing.T) {
	examples := []struct {
		input string
		want  int
	}{
		{"rybryb", 32},
		{"vrvbvg", 33},
		{"groovyyoyo", 55},
		{"roygbvroygbvroygbv", 103},
	}

	for _, example := range examples {
		t.Run(example.input, func(t *testing.T) {
			got := rearrangedTotalDistance(parse(strings.NewReader(example.input)))
			if got != example.want {
				t.Errorf("got %d, want %d", got, example.want)
			}
		})
	}
}

func TestRearrangedTotalDistanceBySlice(t *testing.T) {
	examples := []struct {
		input string
		want  int
	}{
		{"rybryb", 32},
		{"vrvbvg", 33},
		{"groovyyoyo", 55},
		{"roygbvroygbvroygbv", 103},
	}

	for _, example := range examples {
		t.Run(example.input, func(t *testing.T) {
			got := rearrangedTotalDistanceBySlice(parse(strings.NewReader(example.input)))
			if got != example.want {
				t.Errorf("got %d, want %d", got, example.want)
			}
		})
	}
}

func readTargets(b *testing.B) []int {
	file, err := os.Open("input.txt")
	if err != nil {
		b.Fatal(err)
	}
	defer file.Close()
	return parse(file)
}

func BenchmarkRearrangedTotalDistance(b *testing.B) {
	targets := readTargets(b)
	for b.Loop() {
		rearrangedTotalDistance(targets)
	}
}

func BenchmarkRearrangedTotalDistanceBySlice(b *testing.B) {
	targets := readTargets(b)
	for b.Loop() {
		rearrangedTotalDistanceBySlice(targets)
	}
}
