package main

import (
	"strings"
	"testing"
)

func TestExamples(t *testing.T) {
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
			got := totalDistance(strings.NewReader(example.program))
			if got != example.want {
				t.Errorf("got %d, want %d", got, example.want)
			}
		})
	}
}
