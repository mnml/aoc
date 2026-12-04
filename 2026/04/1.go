package main

import (
	"fmt"
	"os"
	"strings"
)

func main() {
	input, _ := os.ReadFile("input.txt")
	split := strings.Fields(string(input))

	part1 := 0
	for _, s := range split {
		part1 += fewest(s)
	}
	fmt.Println(part1)
	fmt.Println(fewest(strings.Join(split, "")))
}

func fewest(barcode string) int {
loop:
	for l := 1; ; l++ {
		seen := map[int]rune{}
		for i, r := range barcode {
			if r == '?' {
				continue
			}
			if _, ok := seen[i%l]; !ok {
				seen[i%l] = r
			} else if r != seen[i%l] {
				continue loop
			}
		}
		return l
	}
}
