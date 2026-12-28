package main

import (
	"fmt"
	"os"
	"strings"
)

func main() {
	fmt.Println("AOC::2026::Day01")

	data, _ := os.ReadFile("./day01/sample.txt")
	// data, _ := os.ReadFile("./day01/input.txt")

	for lineData := range strings.Lines(string(data)) {
		line := strings.TrimRight(lineData, "\r\n")
		fmt.Println(line)
	}
}
