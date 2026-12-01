package main

import "testing"

func BenchmarkTwoLoops(b *testing.B) {
	counts := readCounts("input.txt")
	for b.Loop() {
		findTwoLoops(&counts)
	}
}

func BenchmarkSingleLoop(b *testing.B) {
	counts := readCounts("input.txt")
	for b.Loop() {
		findSingleLoop(&counts)
	}
}
