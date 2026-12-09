package day02

import "fmt"

func Part02(input string, _ ...any) string {
	colors := [...]rune{'r', 'o', 'y', 'g', 'b', 'v'}

	instructions := map[rune]int{}

	for _, c := range input {
		instructions[c]++
	}

	distance := 0

	for i := 0; i < len(input); i++ {
		for step := len(colors); step > 0; step-- {
			color := colors[(distance+step)%len(colors)]
			if instructions[color] > 0 {
				distance += step
				instructions[color]--
				break
			}
		}
	}

	return fmt.Sprint(distance)
}
