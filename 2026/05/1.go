package main

import (
	"fmt"
	"os"
	"strconv"
	"strings"
)

func main() {
	input, _ := os.ReadFile("input.txt")
	buttons := strings.Fields(strings.NewReplacer("[", "", "]", "").Replace(string(input)))

	part1, part2 := 0, 0
	queue, presses := []int{0}, map[int]int{0: 0}
	for len(queue) > 0 {
		v := queue[0]
		queue = queue[1:]

		for _, b := range buttons {
			var n int
			switch {
			case b[0] == '*':
				n = v * atoi(b[1:])
			case b[0] == '/':
				n = v / atoi(b[1:])
			case strings.Contains(b, "->"):
				s := strings.Split(b, "->")
				n = atoi(strings.ReplaceAll(strconv.Itoa(v), s[0], s[1]))
			case b == "oct":
				n = atoi(strconv.FormatInt(int64(v), 8))
			case b == "bksp":
				n = v / 10
			default:
				n = v*10 + atoi(b)
			}

			if _, ok := presses[n]; !ok && n <= 9999 {
				queue, presses[n] = append(queue, n), presses[v]+1
				if presses[n] <= 3 {
					part1 += n
				}
				part2 += n
			}
		}
	}
	fmt.Println(part1)
	fmt.Println(part2)
}

func atoi(s string) int {
	n, _ := strconv.Atoi(s)
	return n
}
