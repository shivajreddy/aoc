package main

import (
	"fmt"
	"os"
	"strings"
)

func main() {
	fmt.Println("AOC::2026::Day02")

	data, _ := os.ReadFile("./day02/sample.txt")
	// data, _ := os.ReadFile("./day02/input.txt")

	for lineData := range strings.Lines(string(data)) {
		line := strings.TrimRight(lineData, "\r\n")
		fmt.Println(line)
	}

}
