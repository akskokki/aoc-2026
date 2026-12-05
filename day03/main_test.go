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
		{"example 1", `#...#
.....
.....
.....
#...#`, 1},
		{"example 2", `.#..#
.....
.....
.#..#
.....`, 1},
		{"example 3", `.....
.....
.##..
.##..
.....`, 1},
		{"example 4", `#.###
.##.#
##.##
.#.#.
.##.#`, 1},
		{"example 5", `#..#
.##.
.##.
#..#`, 2},
		{"example 6", `#...#
.....
..#.#
.....
#.#.#`, 2},
		{"example 7", `#...#..
.......
..#...#
.......
#...#..
.......
..#...#`, 2},
		{"example 8", `.##..
.##.#
.....
#.##.
..##.`, 2},
		{"example 9", `#.#.#
.....
#.#.#
.....
#.#.#`, 5},
		{"example 10", `#####
#####
#####
#####
#####`, 30},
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

func TestCountRotatedSquares(t *testing.T) {
	examples := []struct {
		name  string
		input string
		want  int
	}{
		{"example 1", `#...#
.....
.....
.....
#...#`, 1},
		{"example 2", `.#...
....#
.....
#....
...#.`, 1},
		{"example 3", `..#..
.....
#...#
.....
..#..`, 1},
		{"example 4", `....#..
.......
#......
.......
......#
.......
..#....`, 1},
		{"example 5", `#..#..#
.......
.......
#..#..#
.......
.......
#..#..#`, 6},
		{"example 6", `..#....
....#..
.#....#
...#...
#....#.
..#....
....#..`, 6},
		{"example 7", `#.###
.##.#
##.##
.#.#.
.##.#`, 5},
		{"example 8", `#######
#######
#######
#######
#######
#######
#######`, 196},
	}

	for _, example := range examples {
		t.Run(example.name, func(t *testing.T) {
			got := countRotatedSquares(readTrees(strings.NewReader(example.input)))
			if got != example.want {
				t.Errorf("got %d, want %d", got, example.want)
			}
		})
	}
}
