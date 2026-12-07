package main

import (
	"fmt"
	"os"
	"strings"
)

func main() {
	input, _ := os.ReadFile("input.txt")

	rows := []map[string]float64{}
	for _, s := range strings.Split(strings.TrimSpace(string(input)), "\n") {
		r, x, y := map[string]float64{}, 0., 0.
		switch f := strings.Fields(s); f[2] {
		case "at":
			fmt.Sscanf(f[3], "%f,%f", &x, &y)
			r[f[0]] = 1
		case "between":
			r[f[0]], r[f[3]], r[f[5]] = 2, -1, -1
		default:
			fmt.Sscanf(f[2], "%f,%f", &x, &y)
			r[f[0]], r[f[4]] = 1, -1
		}
		r["x"], r["y"] = x, y
		rows = append(rows, r)
	}

	for i, r1 := range rows {
		var p string
		for k, v := range r1 {
			if v != 0 && k != "x" && k != "y" {
				p = k
				break
			}
		}
		for j, r2 := range rows {
			if c := r2[p] / r1[p]; j != i && c != 0 {
				for k, v := range r1 {
					r2[k] -= v * c
				}
			}
		}
	}

	for _, s := range []string{"SHOVEL", "X"} {
		for _, r := range rows {
			if r[s] != 0 {
				fmt.Printf("%.0f,%.0f\n", r["x"]/r[s], r["y"]/r[s])
				break
			}
		}
	}
}
