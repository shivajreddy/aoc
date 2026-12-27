package main

import (
	_ "embed"
	"fmt"
	"os"
	"strings"
)

//go:embed sample.txt
var sampleInput string

func main() {
	// fmt.Println("AOC::2026::Day01: https://adventofcode.com/2026/day/1")
	if err := readInput(); err != nil {
		fmt.Fprintf(os.Stderr, "error: %v\n", err)
		os.Exit(1)
	}
	// fmt.Println("PROGRAM END")
}

func readInput() error {

	for line := range strings.Lines(sampleInput) {
		fmt.Printf("%s\n", strings.TrimRight(line, "\r\n"))
	}
	return nil
}
