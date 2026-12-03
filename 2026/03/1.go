package main

import (
	"fmt"
	"image"
	"os"
	"strings"
)

func main() {
	input, _ := os.ReadFile("input.txt")

	grid := map[image.Point]bool{}
	for y, s := range strings.Fields(string(input)) {
		for x, r := range s {
			if r == '#' {
				grid[image.Point{x, y}] = true
			}
		}
	}

	part1, part2 := 0, 0
	for p := range grid {
		for q := range grid {
			if p == q {
				continue
			}
			d := q.Sub(p)
			r := image.Point{-d.Y, d.X}
			if grid[p.Add(r)] && grid[q.Add(r)] {
				if d.X == 0 {
					part1++
				}
				part2++
			}
		}
	}
	fmt.Println(part1 / 2)
	fmt.Println(part2 / 4)
}
