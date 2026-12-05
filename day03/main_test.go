package main

import (
	"strings"
	"testing"
)

func TestCountSquares(t *testing.T) {
	examples := []struct {
		name  string
		input string
		want  int
	}{
		{"example 1",
			`#.###
.##.#
##.##
.#.#.
.##.#`, 1},
	}

	for _, example := range examples {
		t.Run(example.name, func(t *testing.T) {
			got := countSquares(readTrees(strings.NewReader(example.input)))
			if got != example.want {
				t.Errorf("got %d, want %d", got, example.want)
			}
		})
	}
}
