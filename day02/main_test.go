package main

import (
	"strings"
	"testing"
)

func TestTotalDistance(t *testing.T) {
	examples := []struct {
		program string
		want    int
	}{
		{"obbvb", 16},
		{"roygbv", 11},
		{"vbgyor", 30},
		{"vvvvvv", 35},
	}

	for _, example := range examples {
		t.Run(example.program, func(t *testing.T) {
			got := totalDistance(parse(strings.NewReader(example.program)))
			if got != example.want {
				t.Errorf("got %d, want %d", got, example.want)
			}
		})
	}
}

func TestRearrangedTotalDistance(t *testing.T) {
	examples := []struct {
		program string
		want    int
	}{
		{"rybryb", 32},
		{"vrvbvg", 33},
		{"groovyyoyo", 55},
		{"roygbvroygbvroygbv", 103},
	}

	for _, example := range examples {
		t.Run(example.program, func(t *testing.T) {
			got := rearrangedTotalDistance(parse(strings.NewReader(example.program)))
			if got != example.want {
				t.Errorf("got %d, want %d", got, example.want)
			}
		})
	}
}
