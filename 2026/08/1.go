package main

import (
	"fmt"
	"math"
	"os"
)

func main() {
	input, _ := os.ReadFile("input.txt")

	seed, start, length := "", 0, 0
	fmt.Sscanf(string(input),
		"Seed: %s\nPassword start: %d\nPassword length: %d",
		&seed, &start, &length)

	password := func(start int) (s string) {
		for i := start; i < start+length; i++ {
			j := i
			for j > len(seed) {
				n := int(math.Round(math.Sqrt(2 * float64(j-len(seed)))))
				j = (n*(n+3))/2 - j + len(seed)
			}
			s += string(seed[j-1])
		}
		return s
	}
	fmt.Println(password(start))
	fmt.Println(password(start + 100000000000000))
}
