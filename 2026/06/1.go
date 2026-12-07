package main

import (
	"fmt"
	"image"
	"os"
	"strings"
)

func main() {
	input, _ := os.ReadFile("input.txt")

	lights := map[string][]string{}
	for _, s := range strings.Fields(string(input)) {
		a, conn, _ := strings.Cut(s, "-")
		for _, b := range strings.Split(conn, ",") {
			lights[a] = append(lights[a], b)
			lights[b] = append(lights[b], a)
		}
	}

	corners := map[string]map[string]int{}
	for id := range lights {
		if len(lights[id]) != 2 {
			continue
		}
		corners[id] = map[string]int{id: 0}
		for queue := []string{id}; len(queue) > 0; queue = queue[1:] {
			v := queue[0]
			for _, n := range lights[v] {
				if _, ok := corners[id][n]; !ok {
					queue, corners[id][n] = append(queue, n), corners[id][v]+1
				}
			}
		}
	}

	off := map[int]int{}
	for id := range lights {
		dists := map[int]bool{}
		for _, c := range corners {
			dists[c[id]] = true
			off[c["2"]-c["1"]] = c["2026"] - c["1"]
		}
		if len(dists) == 1 {
			fmt.Println(id)
		}
	}

	ps := map[string]image.Point{"1": {47, 30}, "2": {29, 59}, "3": {56, 35}}
	d := ps["2"].Sub(ps["1"])
	u, v := off[d.X+d.Y], off[d.X-d.Y]
	fmt.Printf("%d,%d\n", (u+v)/2+ps["1"].X, (u-v)/2+ps["1"].Y)
}
