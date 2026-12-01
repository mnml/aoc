package main

import (
	"cmp"
	"fmt"
	"maps"
	"os"
	"slices"
	"strconv"
	"strings"
)

func main() {
	input, _ := os.ReadFile("input.txt")

	counts := map[int]int{}
	for _, s := range strings.Fields(string(input)) {
		n, _ := strconv.Atoi(s)
		counts[n]++
	}

	ids := slices.SortedFunc(maps.Keys(counts), func(a, b int) int {
		return cmp.Compare(counts[a], counts[b])
	})

	fmt.Println(ids[len(ids)-1] * ids[len(ids)-2] * ids[len(ids)-3])
	fmt.Println(ids[0] * ids[1] * ids[2])
}
