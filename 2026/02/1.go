package main

import (
	"fmt"
	"os"
	"slices"
	"strings"
)

func main() {
	input, _ := os.ReadFile("input.txt")

	prg := []int{}
	for _, r := range strings.TrimSpace(string(input)) {
		prg = append(prg, strings.IndexRune("rvbgyo", r))
	}

	fmt.Println(travel(prg))
	fmt.Println(travel(slices.Sorted(slices.Values(prg))))
}

func travel(prg []int) (dist int) {
	a := 0
	for _, b := range prg {
		dist += 6 - (b-a+6)%6
		a = b
	}
	return dist
}
