package main

import (
	"fmt"
	"image"
	"math"
	"os"
	"strings"
)

func main() {
	input, _ := os.ReadFile("input.txt")
	pos := map[string]image.Point{"1": {47, 30}, "2": {29, 59}, "3": {56, 35}}

	lights := map[string][]string{}
	for _, s := range strings.Fields(string(input)) {
		a, conn, _ := strings.Cut(s, "-")
		for _, b := range strings.Split(conn, ",") {
			lights[a] = append(lights[a], b)
			lights[b] = append(lights[b], a)
		}
	}

	part1, shortest := "", math.MaxInt
	for _, ok := pos["2026"]; !ok; _, ok = pos["2026"] {
		for id := range lights {
			dist, sum := map[string]int{id: 0}, 0
			for queue := []string{id}; len(queue) > 0; queue = queue[1:] {
				v := queue[0]
				for _, n := range lights[v] {
					if _, ok := dist[n]; !ok {
						queue, dist[n] = append(queue, n), dist[v]+1
						sum += dist[n]
					}
				}
			}
			if sum < shortest {
				part1, shortest = id, sum
			}

			if _, ok := pos[id]; ok {
				continue
			}
			ps := map[image.Point]bool{}
			for dx := -dist["1"]; dx <= dist["1"]; dx++ {
				dy := dist["1"] - abs(dx)
				ps[image.Point{pos["1"].X + dx, pos["1"].Y + dy}] = true
				ps[image.Point{pos["1"].X + dx, pos["1"].Y - dy}] = true
			}
			for p := range ps {
				for k, q := range pos {
					if abs(q.X-p.X)+abs(q.Y-p.Y) != dist[k] {
						delete(ps, p)
						break
					}
				}
			}
			if len(ps) == 1 {
				for p := range ps {
					pos[id] = p
				}
			}
		}
	}
	fmt.Println(part1)
	fmt.Printf("%d,%d\n", pos["2026"].X, pos["2026"].Y)
}

func abs(x int) int {
	return max(-x, x)
}
