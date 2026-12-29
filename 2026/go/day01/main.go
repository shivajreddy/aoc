package main

import (
	"cmp"
	"fmt"
	"os"
	"slices"
	"strconv"
	"strings"
)

func main() {
	fmt.Println("AOC::2026::Day01")

	// data, _ := os.ReadFile("./day01/sample.txt")
	data, _ := os.ReadFile("./day01/input.txt")

	hm := make(map[int]int)

	for lineData := range strings.Lines(string(data)) {
		line := strings.TrimRight(lineData, "\r\n")
		num, _ := strconv.Atoi(line)
		hm[num]++
	}

	// ordered by value
	type entry struct {
		key int
		val int
	}
	entries := make([]entry, 0, len(hm))
	for k, v := range hm {
		entries = append(entries, entry{key: k, val: v})
	}

	slices.SortFunc(entries, func(a, b entry) int {
		// if c := cmp.Compare(b.val, a.val); c != 0 { value descending
		if c := cmp.Compare(a.val, b.val); c != 0 { // value ascending
			return c
		}
		return cmp.Compare(a.key, b.key) // tie-breaker: key ascending
	})

	res := 1
	const topN = 3

	for _, entry := range entries[:min(topN, len(entries))] {
		res *= entry.key
		// fmt.Printf("%d: %d\n", entry.key, entry.val)
	}

	fmt.Println("RESULT: ", res)
}
