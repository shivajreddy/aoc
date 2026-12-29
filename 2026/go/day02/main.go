package main

import (
	"fmt"
	"os"
	"strings"
)

func main() {
	fmt.Println("AOC::2026::Day02")

	// data, _ := os.ReadFile("./day02/sample.txt")
	data, _ := os.ReadFile("./day02/input.txt")

	program := strings.TrimSpace(string(data))
	// program := "obbvb"
	// program := "roygbv"
	// program := "vbgyor"
	// program := "vvvvvv"

	const cycle = "roygbv"
	pos := map[byte]int{
		'r': 0,
		'o': 1,
		'y': 2,
		'g': 3,
		'b': 4,
		'v': 5,
	}
	cur := 0   // pointer to program
	total := 0 // total distance traveled

	for i := 0; i < len(program); i++ {
		target := pos[program[i]]
		step := (target - cur + len(cycle)) % len(cycle)
		if step == 0 {
			step = len(cycle)
		}
		total += step
		cur = target
	}
	fmt.Println("RESULT: ", total)

}
